package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"
)

// Signal is a message passed through dot!'s server, with who sent it as
// the server knows them.
type Signal struct {
	From Person `json:"from"`
	Room string `json:"room"`
	Kind string `json:"kind"`
	Data string `json:"data,omitempty"`
}

// Signaler passes messages through dot!'s server (Server), or in tests
// straight between sessions in one process (Local).
type Signaler interface {
	send(ctx context.Context, to, room, kind, data string) error
	open(ctx context.Context, room, title, code string) (string, error)
	join(ctx context.Context, code string) (Room, error)
	claim(ctx context.Context, room string) error
	end(ctx context.Context, room string)
}

type signaler = Signaler

// Session is one live session, hosted here or joined.
type Session struct {
	Room, Title string
	Me          Person

	hosting bool   // hosted here
	host    Person // who hosts (Me, when hosting); both change if the host leaves

	wakeFn atomic.Pointer[func()] // something changed: a frame, please

	sig signaler
	ice []webrtc.ICEServer

	mu              sync.Mutex
	links           map[string]*link // person ID → their link
	people          []Person         // the host first
	invited         map[string]bool  // host: lower-case emails of those who came with the code
	code            string           // the room's code
	active          time.Time        // when anyone last changed the notebook
	resting         bool             // host: no one has, for a while, so the server isn't asked
	in              []Msg            // received, for the UI goroutine
	notes           []string         // things to tell the user
	cursors         map[string]Msg   // person ID → where their pointer is
	starving        []string         // host: people waiting for the notebook
	state           string           // "connecting", "live", "ended"
	why             string           // why it ended
	colors          int
	defaultReadOnly bool
	sent            []sentMsg  // what this computer sent lately (see Recent)
	chat            []ChatMsg  // ephemeral in-session chat, cleared on End/Leave
	reactions       []Reaction // transient emoji reactions, cleared on TakeReactions / End
	micOn           bool       // the microphone is unmuted
	mic             *mic       // this computer's audio, created on first use
}

// ChatMsg is one ephemeral chat message in a live room (never persisted).
type ChatMsg struct {
	From Person
	Text string
	At   time.Time
}

// Reaction is one transient emoji reaction in a live room (never persisted).
type Reaction struct {
	From  Person
	Emoji string
	At    time.Time
}

type sentMsg struct {
	at time.Time
	m  Msg
}

// States.
const (
	Connecting = "connecting"
	Live       = "live"
	Moving     = "moving" // the host left: connecting to the new one
	Ended      = "ended"
)

// Hosting says whether this computer hosts the session (it can change:
// when the host leaves, another takes over).
func (s *Session) Hosting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hosting
}

// Host is who hosts the session now.
func (s *Session) Host() Person {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.host
}

// audio returns the session's microphone state, creating it on first use.
// It opens no devices: capture starts only when the mic is turned on.
func (s *Session) audio() *mic {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mic == nil {
		s.mic = newMic()
	}
	s.mic.setRelay(s.hosting)
	return s.mic
}

// MicOn reports whether the microphone is unmuted.
func (s *Session) MicOn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.micOn
}

var errNoMic = errors.New("microphone audio is not available on this platform")

// SetMic unmutes or mutes the microphone. Unmuting starts the audio device;
// Muting stops sending but keeps playing the others.
//
// Every peer connection gets a local audio track when created so SDP always
// negotiates audio; toggling the mic on/off works at any time without
// needing SDP renegotiation.
func (s *Session) SetMic(on bool) {
	s.mu.Lock()
	s.micOn = on
	s.mu.Unlock()
	s.audio().setOn(on, func(err error) {
		s.mu.Lock()
		s.note("Microphone unavailable: %v", err)
		s.micOn = false
		s.mu.Unlock()
		s.wake()
	})
}

// CanWrite reports whether this participant is allowed to edit the notebook.
func (s *Session) CanWrite() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hosting || !s.Me.ReadOnly
}

// AllWritable reports whether newly joining and existing participants default to writable.
func (s *Session) AllWritable() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.defaultReadOnly
}

// SetWritable toggles whether a specific participant (by ID) can write (host only).
func (s *Session) SetWritable(personID string, canWrite bool) {
	s.mu.Lock()
	if !s.hosting {
		s.mu.Unlock()
		return
	}
	for i := range s.people {
		if s.people[i].ID == personID && !s.people[i].Host {
			s.people[i].ReadOnly = !canWrite
		}
	}
	if l := s.links[personID]; l != nil {
		l.who.ReadOnly = !canWrite
	}
	s.mu.Unlock()
	s.sharePeople()
	s.wake()
}

// SetAllWritable toggles whether all non-host participants can write (host only).
func (s *Session) SetAllWritable(canWrite bool) {
	s.mu.Lock()
	if !s.hosting {
		s.mu.Unlock()
		return
	}
	s.defaultReadOnly = !canWrite
	for i := range s.people {
		if !s.people[i].Host {
			s.people[i].ReadOnly = !canWrite
		}
	}
	for _, l := range s.links {
		l.who.ReadOnly = !canWrite
	}
	s.mu.Unlock()
	s.sharePeople()
	s.wake()
}

// Recent are the edits this computer sent in the last few seconds: after
// the host changes, they're sent again, in case the old host left before
// passing them on (they're ignored where they already arrived).
func (s *Session) Recent() []Msg {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Msg
	for _, r := range s.sent {
		if time.Since(r.at) < resendWithin {
			out = append(out, r.m)
		}
	}
	return out
}

// resendWithin is how far back Recent goes.
const resendWithin = 8 * time.Second

// SetWake says what to call when something changes (from any goroutine).
func (s *Session) SetWake(f func()) {
	s.wakeFn.Store(&f)
	f()
}

func (s *Session) wake() {
	if f := s.wakeFn.Load(); f != nil {
		(*f)()
	}
}

func (s *Session) note(format string, args ...any) {
	s.notes = append(s.notes, fmt.Sprintf(format, args...))
}

// Room is a room as the server knows it.
type Room struct {
	Code  string `json:"code"`
	Room  string `json:"room"`
	Title string `json:"title"`
	Host  Person `json:"host"`
}

// Open opens a room for the notebook titled title, hosted here: its code
// is what friends type to join.
func Open(ctx context.Context, me Person, title string, sig signaler, ice []webrtc.ICEServer) (*Session, error) {
	me.Host, me.State, me.Color = true, "here", 0
	s := &Session{Room: "r" + NewID()[1:], Title: title, hosting: true, Me: me, host: me, sig: sig, ice: ice,
		links: map[string]*link{}, people: []Person{me}, invited: map[string]bool{}, cursors: map[string]Msg{}, state: Live}
	code, err := sig.open(ctx, s.Room, title, "")
	if err != nil {
		return nil, err
	}
	s.code, s.active = code, clock()
	register(s)
	if r, ok := sig.(interface{ register(*Session) }); ok {
		r.register(s)
	}
	return s, nil
}

// JoinCode joins the room with that code: asks the server for it, then
// connects to its host. It returns once the room is found; the notebook
// arrives later as a "snapshot" message (Take), or the session ends if it
// can't connect.
func JoinCode(ctx context.Context, me Person, code string, sig signaler, ice []webrtc.ICEServer) (*Session, error) {
	r, err := sig.join(ctx, code)
	if err != nil {
		return nil, err
	}
	r.Host.Host, r.Host.State, r.Host.Color = true, "here", 0
	s := &Session{Room: r.Room, Title: r.Title, Me: me, host: r.Host, sig: sig, ice: ice, code: r.Code, active: clock(),
		links: map[string]*link{}, people: []Person{r.Host, me}, cursors: map[string]Msg{}, state: Connecting}
	register(s)
	if rg, ok := sig.(interface{ register(*Session) }); ok {
		rg.register(s)
	}
	s.dial(r.Host, 3, 20*time.Second, "couldn't connect to "+r.Host.First()+". Their network, or yours, may block it")
	return s, nil
}

// restAfter is how long a room goes without anyone changing the notebook
// before it rests: its host stops asking dot!'s server for news, so the
// server can sleep. People in it carry on (their computers talk directly);
// new people can't join until someone writes again.
const restAfter = 10 * time.Minute

// clock is the time (tests move it).
var clock = time.Now

// Resting says whether the room is resting (see restAfter).
func (s *Session) Resting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.resting
}

// wokeBy: someone changed the notebook (or came to join). A resting room
// opens again, with its code. With mu held.
func (s *Session) wokeBy() {
	s.active = clock()
	if !s.resting {
		return
	}
	s.resting = false
	s.note("The room is open to new people again")
	go func() {
		s.reopen()
		startPolling()
	}()
}

// reopen tells the server the room is here again, with the same code if
// it can (a new one if someone else took it meanwhile).
func (s *Session) reopen() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second) // the server may be asleep
	defer cancel()
	s.mu.Lock()
	old := s.code
	s.mu.Unlock()
	code, err := s.sig.open(ctx, s.Room, s.Title, old)
	if err != nil || code == "" {
		return
	}
	s.mu.Lock()
	if code != old {
		s.code = code
		s.note("The room's code is now %s", code)
	}
	s.mu.Unlock()
	s.wake()
}

// needsServer says whether this session has anything to hear from dot!'s
// server: someone connecting, or a host whose room isn't resting. Being
// asked turns a quiet host's room to resting.
func (s *Session) needsServer() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.state == Ended:
		return false
	case s.state == Connecting || s.state == Moving:
		return true
	case !s.hosting || s.resting:
		return false
	case clock().Sub(s.active) > restAfter:
		s.resting = true
		mins := max(1, int(restAfter/time.Minute))
		unit := "minutes"
		if mins == 1 {
			unit = "minute"
		}
		s.note("No one has written for %d %s: the room rests, and dot!'s server isn't asked anything. You carry on; it opens to new people again when anyone writes", mins, unit)
		go s.wake()
		return false
	}
	return true
}

// Code is the room's code, to give friends.
func (s *Session) Code() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.code
}

// dial connects to host: an offer through the server, their answer back,
// then the notebook. With no notebook within wait, it tries again (tries
// times in all): a new host may not be ready for the others yet.
func (s *Session) dial(host Person, tries int, wait time.Duration, fail string) {
	go func() {
		for try := 0; try < tries; try++ {
			s.mu.Lock()
			gone := s.state == Ended || s.host.ID != host.ID
			s.mu.Unlock()
			if gone {
				return
			}
			l, err := s.offerTo(host)
			if err == nil {
				deadline := time.Now().Add(wait)
				extended := false
				for time.Now().Before(deadline) {
					s.mu.Lock()
					st, same := s.state, s.host.ID == host.ID
					s.mu.Unlock()
					if st == Live || st == Ended || !same {
						return // in (or over, or another host now)
					}
					if !extended && l.opened.Load() {
						extended = true
						deadline = time.Now().Add(45 * time.Second) // DataChannel open; wait for snapshot
					}
					time.Sleep(150 * time.Millisecond)
				}
				s.mu.Lock()
				l.retired = true // not this one: try again
				if s.links[host.ID] == l {
					delete(s.links, host.ID)
				}
				s.mu.Unlock()
				l.close()
			} else {
				time.Sleep(time.Second)
			}
		}
		s.end(fail)
	}()
}

// offerTo starts a connection to host and sends them the offer.
func (s *Session) offerTo(host Person) (*link, error) {
	pc, err := newPC(s.ice)
	if err != nil {
		return nil, err
	}
	dc, err := pc.CreateDataChannel("dot", nil)
	if err != nil {
		pc.Close()
		return nil, err
	}
	l := s.newLink(pc, host)
	if err := s.audio().addSend(pc); err != nil && !errors.Is(err, errNoMic) {
		s.mu.Lock()
		s.note("Microphone: %v", err)
		s.mu.Unlock()
	}
	l.onOpen = func(l *link) {
		s.mu.Lock()
		me, back := s.Me, s.state == Moving
		s.mu.Unlock()
		s.sendTo(l, Msg{T: "hello", Who: &me, Stay: back})
	}
	l.attach(dc)
	s.mu.Lock()
	if old := s.links[host.ID]; old != nil {
		old.retired = true
		go old.close()
	}
	s.links[host.ID] = l
	s.mu.Unlock()
	offer, err := pc.CreateOffer(nil)
	if err == nil {
		err = pc.SetLocalDescription(offer)
	}
	var sdp string
	if err == nil {
		sdp, err = gathered(pc)
	}
	if err == nil {
		err = s.sig.send(context.Background(), host.ID, s.Room, "offer", sdp)
	}
	if err != nil {
		s.mu.Lock()
		l.retired = true
		if s.links[host.ID] == l {
			delete(s.links, host.ID)
		}
		s.mu.Unlock()
		l.close()
		return nil, err
	}
	return l, nil
}

func (s *Session) newLink(pc *webrtc.PeerConnection, who Person) *link {
	l := newLink(pc, who)
	l.onMsg = s.received
	l.onEnd = s.lost
	pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if track.Kind() == webrtc.RTPCodecTypeAudio {
			s.audio().receive(track, pc)
		}
	})
	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		if st == webrtc.PeerConnectionStateFailed || st == webrtc.PeerConnectionStateClosed {
			s.audio().removeSend(pc)
			l.close()
		}
	})
	return l
}

// signal handles a message from the server for this session.
func (s *Session) signal(sg Signal) {
	switch sg.Kind {
	case "knock": // someone came with the code (the server says who)
		s.mu.Lock()
		s.wokeBy()
		if s.hosting {
			if sg.From.ID != "" {
				s.invited["id:"+sg.From.ID] = true
			}
			if sg.From.Email != "" {
				s.invited[strings.ToLower(sg.From.Email)] = true
			}
			s.setPerson(sg.From, "joining")
		}
		s.mu.Unlock()
	case "offer":
		s.mu.Lock()
		hosting := s.hosting
		s.mu.Unlock()
		if hosting {
			go s.answer(sg)
		}
		return
	case "answer":
		s.mu.Lock()
		hosting := s.hosting
		hostID := s.host.ID
		l := s.links[sg.From.ID]
		retired := l == nil || l.retired
		s.mu.Unlock()
		if !hosting && !retired && sg.From.ID == hostID {
			// An answer to an earlier try doesn't fit: that try is over anyway.
			l.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sg.Data})
		}
	default:
		return
	}
	s.wake()
}

// setPerson records p as in state, keeping their colour. With mu held.
func (s *Session) setPerson(p Person, state string) {
	for i, q := range s.people {
		if q.ID == p.ID && p.ID != "" || strings.EqualFold(q.Email, p.Email) {
			p.Color, p.Host, p.ReadOnly = q.Color, q.Host, q.ReadOnly
			if p.Color < 0 && state == "here" {
				s.colors++
				p.Color = s.colors
			}
			p.State = state
			s.people[i] = p
			return
		}
	}
	p.State, p.Color = state, -1
	if !p.Host {
		p.ReadOnly = s.defaultReadOnly
	}
	if state == "here" {
		s.colors++
		p.Color = s.colors
	}
	s.people = append(s.people, p)
}

// answer lets an invited person in: the host's half of connecting.
func (s *Session) answer(sg Signal) {
	s.mu.Lock()
	invited := (sg.From.ID != "" && s.invited["id:"+sg.From.ID]) ||
		(sg.From.Email != "" && s.invited[strings.ToLower(sg.From.Email)])
	ok := invited && s.hosting && s.state != Ended
	s.mu.Unlock()
	if !ok {
		return // not someone who came with the code
	}
	pc, err := newPC(s.ice)
	if err != nil {
		return
	}
	l := s.newLink(pc, sg.From)
	pc.OnDataChannel(func(dc *webrtc.DataChannel) { l.attach(dc) })
	s.mu.Lock()
	if !s.hosting || s.state == Ended {
		s.mu.Unlock()
		pc.Close()
		return
	}
	old := s.links[sg.From.ID]
	if old != nil {
		old.retired = true
	}
	s.links[sg.From.ID] = l
	s.setPerson(sg.From, "joining")
	s.mu.Unlock()
	if old != nil {
		old.close() // they're joining again
	}
	s.wake()
	err = pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sg.Data})
	if err == nil {
		if aerr := s.audio().addSend(pc); aerr != nil && !errors.Is(aerr, errNoMic) {
			s.mu.Lock()
			s.note("Microphone: %v", aerr)
			s.mu.Unlock()
		}
	}
	var ans webrtc.SessionDescription
	if err == nil {
		ans, err = pc.CreateAnswer(nil)
	}
	if err == nil {
		err = pc.SetLocalDescription(ans)
	}
	var sdp string
	if err == nil {
		sdp, err = gathered(pc)
	}
	if err == nil {
		err = s.sig.send(context.Background(), sg.From.ID, s.Room, "answer", sdp)
	}
	if err != nil {
		s.mu.Lock()
		l.retired = true
		if s.links[sg.From.ID] == l {
			delete(s.links, sg.From.ID)
		}
		s.mu.Unlock()
		l.close()
	}
}

// received handles a message from a link (a link's goroutine).
func (s *Session) received(l *link, b []byte) {
	var m Msg
	if json.Unmarshal(b, &m) != nil {
		return
	}
	s.mu.Lock()
	defer s.wake()
	defer s.mu.Unlock()
	if m.T != "cursor" && m.T != "peers" {
		s.wokeBy()
	}
	if s.state == Ended {
		return
	}
	if s.hosting {
		m.From = l.who.ID // who it's from is the host's to say
		switch m.T {
		case "hello":
			if m.Who != nil {
				who := l.who
				who.Name, who.Avatar = m.Who.Name, m.Who.Avatar
				s.setPerson(who, "here")
				for _, p := range s.people {
					if p.ID == who.ID {
						who.ReadOnly = p.ReadOnly
						break
					}
				}
				l.who = who
				if !m.Stay { // not someone coming back after the host changed
					s.note("%s joined", who.First())
				}
				s.starving = append(s.starving, who.ID)
			}
			return
		case "bye":
			go l.close()
			return
		case "snapshot", "peers":
			return // only the host sends those
		case "chat":
			if txt := strings.TrimSpace(m.Text); txt != "" {
				sender := s.personByID(l.who.ID, l.who)
				s.appendChat(sender, txt, chatTime(m.At))
				m.Text = txt
				s.forward(l, m)
			}
			return
		case "react":
			if em := strings.TrimSpace(m.Emoji); em != "" {
				sender := s.personByID(l.who.ID, l.who)
				s.reactions = append(s.reactions, Reaction{From: sender, Emoji: em, At: time.Now()})
				m.Emoji = em
				s.forward(l, m)
			}
			return
		case "cursor":
			s.cursors[m.From] = m
		case "op", "page", "pages", "asset":
			if l.who.ReadOnly {
				return
			}
			s.in = append(s.in, m)
		default:
			s.in = append(s.in, m)
		}
		s.forward(l, m)
		return
	}
	// A guest hears from the host, who also passes on the others'.
	switch m.T {
	case "peers":
		s.people = m.Peers
		present := make(map[string]bool, len(s.people))
		for i, p := range s.people {
			present[p.ID] = true
			if p.ID == s.Me.ID {
				s.Me.Color = s.people[i].Color
				s.Me.ReadOnly = s.people[i].ReadOnly
			}
		}
		for id := range s.cursors {
			if !present[id] {
				delete(s.cursors, id)
			}
		}
	case "cursor":
		s.cursors[m.From] = m
	case "chat":
		if txt := strings.TrimSpace(m.Text); txt != "" {
			sender := s.personByID(m.From, Person{ID: m.From, Name: "Someone"})
			s.appendChat(sender, txt, chatTime(m.At))
		}
	case "react":
		if em := strings.TrimSpace(m.Emoji); em != "" {
			sender := s.personByID(m.From, Person{ID: m.From, Name: "Someone"})
			s.reactions = append(s.reactions, Reaction{From: sender, Emoji: em, At: time.Now()})
		}
	case "bye":
		if m.Stay { // the host left; the others carry on
			l.retired = true
			go l.close()
			s.moveOn()
			return
		}
		s.state, s.why = Ended, s.host.First()+" ended the session"
		go l.close()
	case "snapshot":
		if l.who.ID != s.host.ID {
			return
		}
		s.state = Live
		s.in = append(s.in, m)
	default:
		s.in = append(s.in, m)
	}
}

// forward passes a guest's message on to the others. With mu held.
func (s *Session) forward(from *link, m Msg) {
	b, _ := json.Marshal(m)
	for _, l := range s.links {
		switch {
		case l == from:
		case l.ready:
			l.send(b)
		case l.pending && m.T != "cursor":
			l.held = append(l.held, b)
		}
	}
}

// lost: a link ended.
func (s *Session) lost(l *link) {
	s.mu.Lock()
	if s.links[l.who.ID] != l {
		s.mu.Unlock()
		return
	}
	delete(s.links, l.who.ID)
	delete(s.cursors, l.who.ID)
	if s.hosting {
		for i, p := range s.people {
			if p.ID == l.who.ID && p.State == "here" {
				s.people[i].State = "left"
				s.note("%s left", p.First())
			}
		}
		s.mu.Unlock()
		s.sharePeople()
	} else {
		switch {
		case l.retired || s.state == Ended || s.state == Connecting:
			// a try that didn't work (dial tries again), or over anyway
		case l.who.ID == s.host.ID:
			s.moveOn() // the host went without a word: carry on with another
		}
		s.mu.Unlock()
	}
	s.wake()
}

// moveOn: the host left, and the others carry on. Whoever joined first
// of those still here hosts now; everyone works that out the same way,
// from the last list of who's here. With mu held.
func (s *Session) moveOn() {
	old := s.host
	var rest []Person
	for _, p := range s.people {
		if p.State == "here" && p.ID != old.ID {
			p.Host = false
			rest = append(rest, p)
		}
	}
	if len(rest) < 2 { // only me
		s.state, s.why = Ended, old.First()+" left, and no one else is here"
		go unregister(s)
		return
	}
	next := &rest[0]
	next.Host = true
	next.ReadOnly = false
	s.people, s.host = rest, *next
	delete(s.cursors, old.ID)
	if next.ID == s.Me.ID { // me
		s.hosting, s.Me.Host, s.Me.ReadOnly = true, true, false
		if s.mic != nil {
			s.mic.setRelay(true)
		}
		s.invited = map[string]bool{}
		for i, p := range s.people {
			s.colors = max(s.colors, p.Color)
			if p.ID != s.Me.ID {
				s.invited[strings.ToLower(p.Email)] = true
				s.people[i].State = "joining" // until they reconnect
			}
		}
		s.state = Live
		s.note("%s left. You're hosting now", old.First())
		s.resting, s.active = false, clock()
		go func() { // the room's code leads to me now
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if s.sig.claim(ctx, s.Room) != nil { // it had rested away: open it again
				s.reopen()
			}
			startPolling()
		}()
		return
	}
	s.state = Moving
	go startPolling() // to hear the new host's answer
	s.note("%s left. %s is hosting now", old.First(), next.First())
	s.dial(*next, 10, 4*time.Second, "couldn't reconnect to "+next.First())
}

// sharePeople tells everyone who's here.
func (s *Session) sharePeople() {
	s.mu.Lock()
	var here []Person
	for _, p := range s.people {
		if p.State == "here" {
			here = append(here, p)
		}
	}
	b, _ := json.Marshal(Msg{T: "peers", Peers: here})
	for _, l := range s.links {
		if l.ready {
			l.send(b)
		}
	}
	s.mu.Unlock()
}

func (s *Session) sendTo(l *link, m Msg) {
	b, _ := json.Marshal(m)
	l.send(b)
}

// ---- for the UI goroutine ----

// Take is what arrived since last time: edits to apply, and (for a
// guest) the notebook.
func (s *Session) Take() []Msg {
	s.mu.Lock()
	defer s.mu.Unlock()
	in := s.in
	s.in = nil
	return in
}

// Notes are things to tell the user ("Bob joined"), once.
func (s *Session) Notes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.notes
	s.notes = nil
	return n
}

// Waiting are the people (host) who've joined and need the notebook.
// From now on their edits are kept for them; Admit sends them the
// notebook as it was when Waiting was called, then those edits.
func (s *Session) Waiting() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := s.starving
	s.starving = nil
	for _, id := range ids {
		if l := s.links[id]; l != nil {
			l.pending = true
		}
	}
	return ids
}

// Admit gives the people Waiting named the notebook (snapshot), then the
// edits since, and lets them have every edit from now on. It can be
// called from any goroutine.
func (s *Session) Admit(ids []string, snapshot Msg) {
	b, _ := json.Marshal(snapshot)
	s.mu.Lock()
	for _, id := range ids {
		if l := s.links[id]; l != nil {
			l.send(b)
			for _, e := range l.held {
				l.send(e)
			}
			l.held, l.pending, l.ready = nil, false, true
		}
	}
	s.mu.Unlock()
	s.sharePeople()
	s.wake()
}

// Send sends edits (or a cursor) to everyone else.
func (s *Session) Send(ms ...Msg) {
	if len(ms) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == Ended {
		return
	}
	now := time.Now()
	keep := s.sent[:0]
	for _, r := range s.sent {
		if now.Sub(r.at) < resendWithin {
			keep = append(keep, r)
		}
	}
	s.sent = keep
	for _, m := range ms {
		m.From = s.Me.ID
		if m.T != "cursor" {
			s.wokeBy()
			s.sent = append(s.sent, sentMsg{now, m})
		}
		b, _ := json.Marshal(m)
		for _, l := range s.links {
			switch {
			case l.ready || !s.hosting:
				l.send(b)
			case l.pending && m.T != "cursor":
				l.held = append(l.held, b)
			}
		}
	}
}

// People is everyone in the session: the host first, then the others
// (including those on their way in).
func (s *Session) People() []Person {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.people)
}

// Cursors are where the others' pointers are, by person ID.
func (s *Session) Cursors() map[string]Msg {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]Msg, len(s.cursors))
	for k, v := range s.cursors {
		if k != s.Me.ID {
			out[k] = v
		}
	}
	return out
}

const maxChat = 200

func chatTime(sec int64) time.Time {
	if sec <= 0 {
		return time.Now()
	}
	return time.Unix(sec, 0)
}

func (s *Session) personByID(id string, fallback Person) Person {
	for _, p := range s.people {
		if p.ID == id && id != "" {
			return p
		}
	}
	return fallback
}

func (s *Session) appendChat(from Person, text string, at time.Time) {
	if len(s.chat) >= maxChat {
		copy(s.chat, s.chat[1:])
		s.chat = s.chat[:maxChat-1]
	}
	s.chat = append(s.chat, ChatMsg{From: from, Text: text, At: at})
}

// Chat returns a copy of the session's in-memory chat messages.
func (s *Session) Chat() []ChatMsg {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]ChatMsg, len(s.chat))
	copy(out, s.chat)
	return out
}

// SendChat broadcasts a transient chat message to everyone in the room.
func (s *Session) SendChat(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	now := time.Now()
	s.mu.Lock()
	if s.state == Ended {
		s.mu.Unlock()
		return
	}
	s.appendChat(s.Me, text, now)
	b, _ := json.Marshal(Msg{T: "chat", From: s.Me.ID, Text: text, At: now.Unix()})
	for _, l := range s.links {
		if l.ready || !s.hosting {
			l.send(b)
		}
	}
	s.mu.Unlock()
	s.wake()
}

// TakeReactions returns and clears transient emoji reactions received since last frame.
func (s *Session) TakeReactions() []Reaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.reactions
	s.reactions = nil
	return out
}

// SendReaction broadcasts a transient emoji reaction to everyone in the room.
func (s *Session) SendReaction(emoji string) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		return
	}
	now := time.Now()
	s.mu.Lock()
	if s.state == Ended {
		s.mu.Unlock()
		return
	}
	s.reactions = append(s.reactions, Reaction{From: s.Me, Emoji: emoji, At: now})
	b, _ := json.Marshal(Msg{T: "react", From: s.Me.ID, Emoji: emoji})
	for _, l := range s.links {
		if l.ready || !s.hosting {
			l.send(b)
		}
	}
	s.mu.Unlock()
	s.wake()
}

// State is how the session is: Connecting, Live or Ended (and why).
func (s *Session) State() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state, s.why
}

// End ends it: the host ends it for everyone; a guest leaves.
func (s *Session) End() {
	s.mu.Lock()
	if s.state == Ended {
		s.mu.Unlock()
		return
	}
	b, _ := json.Marshal(Msg{T: "bye", From: s.Me.ID})
	links := make([]*link, 0, len(s.links))
	for _, l := range s.links {
		l.send(b)
		links = append(links, l)
	}
	hosting := s.hosting
	s.state = Ended
	s.chat = nil
	s.reactions = nil
	s.mu.Unlock()
	unregister(s)
	s.audio().shutdown()
	go func() {
		time.Sleep(300 * time.Millisecond) // let the goodbye go
		for _, l := range links {
			l.close()
		}
		if hosting {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			s.sig.end(ctx, s.Room)
			cancel()
		}
	}()
}

// Leave (host) leaves, but the others carry on with a new host; for a
// guest it's End.
func (s *Session) Leave() {
	s.mu.Lock()
	if !s.hosting {
		s.mu.Unlock()
		s.End()
		return
	}
	if s.state == Ended {
		s.mu.Unlock()
		return
	}
	b, _ := json.Marshal(Msg{T: "bye", From: s.Me.ID, Stay: true})
	links := make([]*link, 0, len(s.links))
	for _, l := range s.links {
		l.send(b)
		links = append(links, l)
	}
	s.state = Ended
	s.chat = nil
	s.reactions = nil
	s.mu.Unlock()
	unregister(s)
	s.audio().shutdown()
	go func() {
		time.Sleep(300 * time.Millisecond) // let the goodbye go
		for _, l := range links {
			l.close()
		}
	}()
}

func (s *Session) end(why string) {
	s.mu.Lock()
	if s.state == Ended {
		s.mu.Unlock()
		return
	}
	s.state, s.why = Ended, why
	s.chat = nil
	s.reactions = nil
	links := make([]*link, 0, len(s.links))
	for _, l := range s.links {
		links = append(links, l)
	}
	s.mu.Unlock()
	unregister(s)
	s.audio().shutdown()
	for _, l := range links {
		l.close()
	}
	s.wake()
}

// ---- sessions by room, for the server's messages ----

var rooms = struct {
	sync.Mutex
	m map[string]*Session
}{m: map[string]*Session{}}

func register(s *Session) {
	rooms.Lock()
	rooms.m[s.Room] = s
	rooms.Unlock()
	startPolling()
}

func unregister(s *Session) {
	rooms.Lock()
	if rooms.m[s.Room] == s {
		delete(rooms.m, s.Room)
	}
	rooms.Unlock()
}

// route passes a server message to its session.
func route(sg Signal) {
	rooms.Lock()
	s := rooms.m[sg.Room]
	rooms.Unlock()
	if s != nil {
		s.signal(sg)
	}
}
