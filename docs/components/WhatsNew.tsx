"use client";

import { AnimatePresence, motion, useInView } from "motion/react";
import { useEffect, useRef, useState } from "react";
import { AppWindow, Cloud, CloudOff, Eraser, Eye, FileX, Hand, Highlighter, Lasso, Layers, PenLine, Plus, Redo2, Search as SearchIcon, Settings, Sun, Undo2, UserRound } from "lucide-react";
import { Avatar, Logo, Reveal, useGlow } from "./ui";

function Tile({ children, span = 1, minH = 0 }: { children: React.ReactNode; span?: number; minH?: number }) {
  const ref = useGlow<HTMLDivElement>();
  return (
    <motion.div ref={ref} className="card glow new-tile" initial={{ opacity: 0, y: 30 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.8, ease: [0.22, 1, 0.36, 1] }} style={{ gridColumn: `span ${span}`, padding: 26, minHeight: minH }}>
      {children}
    </motion.div>
  );
}
function Head({ tag, title, body }: { tag: string; title: string; body: string }) {
  return (
    <>
      <span style={{ fontSize: 11.5, fontWeight: 800, letterSpacing: ".08em", padding: "3px 9px", borderRadius: 999, background: "rgba(139,92,246,.16)", color: "var(--violet-2)" }}>{tag}</span>
      <h3 style={{ fontSize: 23, letterSpacing: "-0.02em", margin: "12px 0 6px", lineHeight: 1.15 }}>{title}</h3>
      <p style={{ color: "var(--muted)", margin: 0, fontSize: 15 }}>{body}</p>
    </>
  );
}

// 0.16: the tablet. A tablet with dot!'s tablet layout (undo at the left,
// the tools in the middle, the page's buttons at the right), and a pen
// writing on the page; the gestures beside it.
const GESTURES = [
  ["Stylus", "real pressure and tilt; the eraser end erases"],
  ["One finger", "writes, or moves the page once you've used a pen"],
  ["Pinch", "zooms around your fingers"],
  ["Two-finger tap", "undo · three fingers: redo"],
  ["Palm", "ignored while you write"],
  ["Long press", "a notebook's menu"],
];
function TabletTile() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [round, setRound] = useState(0);
  useEffect(() => {
    if (!inView) return;
    const t = setTimeout(() => setRound((r) => r + 1), 4200);
    return () => clearTimeout(t);
  }, [inView, round]);
  const bar = { display: "flex", alignItems: "center", gap: 7, padding: "5px 8px", borderRadius: 999, background: "#24252b", boxShadow: "0 0 0 1px rgba(255,255,255,.07)" } as const;
  const icon = (I: typeof Undo2, on = false) => (
    <span style={{ width: 20, height: 20, borderRadius: 6, display: "grid", placeItems: "center", background: on ? "var(--violet)" : "transparent" }}>
      <I size={12} color={on ? "#fff" : "#b9b8c6"} />
    </span>
  );
  return (
    <Tile span={3} minH={320}>
      <div className="acc-grid">
        <div>
          <Head tag="0.16 · TABLETS & PHONES" title="dot! on your Android tablet and phone." body="The same notebooks, PDFs, Analytics and badges, made for a finger and a pen: bigger buttons, no menu bar, and the page's buttons tucked behind an eye button until you want them. On a phone the tools sit at the bottom, in reach of your thumb. It turns with the device, and updates itself." />
          <div style={{ display: "grid", gap: 6, marginTop: 16 }}>
            {GESTURES.map(([g, what]) => (
              <div key={g} style={{ fontSize: 14, color: "var(--muted)" }}>
                <b style={{ color: "var(--text, #ececf1)", fontWeight: 650 }}>{g}</b> · {what}
              </div>
            ))}
          </div>
        </div>
        <div ref={ref} style={{ display: "grid", placeItems: "center" }}>
          <div style={{ width: "100%", maxWidth: 440, aspectRatio: "16 / 10.5", borderRadius: 26, padding: 12, background: "#0d0d10",
            boxShadow: "0 0 0 1.5px #2e2f38, 0 30px 70px rgba(0,0,0,.55), 0 0 60px rgba(139,92,246,.18)" }}>
            <div style={{ position: "relative", width: "100%", height: "100%", borderRadius: 16, overflow: "hidden", background: "#17181d" }}>
              {/* the page */}
              <div style={{ position: "absolute", left: "17%", right: "17%", top: 30, bottom: 0, background: "#fbf6e4",
                backgroundImage: "repeating-linear-gradient(to bottom, transparent 0 17px, rgba(90,140,210,.35) 17px 18px)" }} />
              {/* the top bar: undo · tools · the page's buttons */}
              <div style={{ position: "absolute", top: 8, left: 8, right: 8, display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                <div style={bar}>{icon(Undo2)}{icon(Redo2)}</div>
                <div style={bar}>{icon(Lasso)}{icon(PenLine, true)}{icon(Highlighter)}{icon(Eraser)}{icon(Hand)}</div>
                <div style={bar}>{icon(Layers)}{icon(Settings)}</div>
              </div>
              <div style={{ position: "absolute", bottom: 8, left: 8, ...bar }}>{icon(Eye)}</div>
              {/* writing */}
              <svg viewBox="0 0 300 140" style={{ position: "absolute", left: "17%", right: "17%", top: 42, width: "66%", height: "70%" }}>
                <motion.path key={round} d="M24 74 C 34 40, 60 40, 58 70 C 56 96, 30 98, 32 76 C 36 52, 70 46, 74 72 L 76 92 M 74 30 L 74 92 M 98 74 C 92 56, 122 52, 124 74 C 126 96, 96 98, 98 76 M 150 40 L 150 92 C 150 98, 158 100, 166 94 M 138 58 L 164 58 M 192 34 L 190 78 M 190 92 L 190 94"
                  fill="none" stroke="#2a2550" strokeWidth={4.5} strokeLinecap="round" strokeLinejoin="round"
                  initial={{ pathLength: 0 }} animate={{ pathLength: inView ? 1 : 0 }} transition={{ duration: 2.4, ease: "easeInOut" }} />
              </svg>
            </div>
          </div>
        </div>
      </div>
    </Tile>
  );
}

// ⌘P: two halves slide together into the search bar, then it finds things.
const SEARCH_ROWS = [
  { icon: Sun, label: "Light · dark theme", where: "View", key: "⇧⌘D" },
  { icon: Settings, label: "Theme", where: "Settings · Appearance", key: "" },
];
function Search() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [round, setRound] = useState(0); // restarts the whole thing
  const [typed, setTyped] = useState(0);
  const word = "dark";
  useEffect(() => {
    if (!inView) return;
    setTyped(0);
    const timers: ReturnType<typeof setTimeout>[] = [];
    for (let i = 1; i <= word.length; i++) timers.push(setTimeout(() => setTyped(i), 700 + i * 140));
    timers.push(setTimeout(() => setRound((r) => r + 1), 5200));
    return () => timers.forEach(clearTimeout);
  }, [inView, round]);
  const bar = (
    <div style={{ display: "flex", alignItems: "center", gap: 12, padding: "14px 16px", background: "#222329", borderRadius: 14, boxShadow: "0 0 0 1px rgba(255,255,255,.08), 0 18px 50px rgba(0,0,0,.45)" }}>
      <SearchIcon size={18} color="#9b9aab" />
      <span style={{ flex: 1, fontSize: 16, color: typed ? "#ececf1" : "#6c6b7b", whiteSpace: "nowrap", overflow: "hidden" }}>
        {typed ? word.slice(0, typed) : "Search notebooks, pages, settings, actions…"}
        <span className="caret" />
      </span>
      <span className="cap">esc</span>
    </div>
  );
  const halves = [{ clip: "inset(-40px 50% -40px -40px)", from: -90 }, { clip: "inset(-40px -40px -40px 50%)", from: 90 }];
  return (
    <Tile span={3} minH={300}>
      <div className="acc-grid">
        <div>
          <Head tag="0.13 · SEARCH" title="Find anything with ⌘P." body="One box for the whole app: any notebook by name, a page like Analytics or the Leaderboard, any setting, or anything a shortcut does. Ctrl+P on Windows and Linux." />
          <p style={{ color: "var(--faint)", margin: "14px 0 0", fontSize: 14 }}>Try “dark mode”, “autosave” or a notebook&apos;s name. The Keyboard shortcuts page has a search box too.</p>
        </div>
        <div ref={ref} style={{ position: "relative", minHeight: 210 }}>
          <div style={{ position: "relative", height: 54 }}>
            {halves.map((h, i) => (
              <motion.div key={`${round}-${i}`} initial={{ x: h.from }} animate={{ x: inView ? 0 : h.from }} transition={{ duration: 0.45, ease: [0.22, 1, 0.36, 1] }}
                style={{ position: "absolute", inset: 0, clipPath: h.clip }}>{bar}</motion.div>
            ))}
          </div>
          <AnimatePresence>
            {typed === word.length && (
              <motion.div key={round} initial={{ opacity: 0, height: 0 }} animate={{ opacity: 1, height: "auto" }} exit={{ opacity: 0 }} transition={{ duration: 0.3 }}
                style={{ overflow: "hidden", marginTop: 8, borderRadius: 14, background: "#222329", boxShadow: "0 0 0 1px rgba(255,255,255,.08)" }}>
                <div style={{ padding: 6 }}>
                  {SEARCH_ROWS.map((r, i) => (
                    <div key={r.label} style={{ display: "flex", alignItems: "center", gap: 12, padding: "9px 12px", borderRadius: 9, background: i === 0 ? "rgba(139,92,246,.16)" : "transparent", fontSize: 14.5 }}>
                      <r.icon size={16} color={i === 0 ? "#ececf1" : "#9b9aab"} />
                      <span>{r.label.split("dark").flatMap((part, j) => (j ? [<b key={j}>dark</b>, part] : [part]))}</span>
                      <span style={{ color: "var(--muted)", fontSize: 12 }}>{r.where}</span>
                      {r.key && <span className="cap" style={{ marginLeft: "auto" }}>{r.key}</span>}
                    </div>
                  ))}
                </div>
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      </div>
    </Tile>
  );
}

// Two windows, two Google accounts.
function Accounts() {
  const [menu, setMenu] = useState(false);
  const mini = (email: string, initials: string, hue: string, level: number, mins: string) => (
    <div style={{ borderRadius: 12, overflow: "hidden", background: "#16161a", boxShadow: "0 24px 60px rgba(0,0,0,.6), 0 0 0 1px rgba(255,255,255,.08)" }}>
      <div style={{ height: 28, display: "flex", alignItems: "center", gap: 6, padding: "0 10px", background: "#26262b", fontSize: 11, color: "#c9c8d3" }}>
        <i style={{ width: 9, height: 9, borderRadius: "50%", background: "#ff5f57" }} /><i style={{ width: 9, height: 9, borderRadius: "50%", background: "#febc2e" }} /><i style={{ width: 9, height: 9, borderRadius: "50%", background: "#28c840" }} />
        <span style={{ flex: 1, textAlign: "center", marginRight: 30, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>Home — dot! · {email}</span>
      </div>
      <div style={{ padding: 14, background: "linear-gradient(160deg, rgba(91,63,196,.35), #16161a 70%)" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}><Logo size={20} /><b style={{ fontSize: 15 }}>dot<span style={{ color: "var(--violet)" }}>!</span></b></div>
        <div style={{ display: "flex", alignItems: "center", gap: 10, marginTop: 14 }}>
          <Avatar initials={initials} hue={hue} size={40} ring={hue} />
          <div><div style={{ fontWeight: 700, fontSize: 14 }}>Good evening.</div><div style={{ color: "var(--muted)", fontSize: 11.5 }}>Level {level} · {mins} today</div></div>
        </div>
      </div>
    </div>
  );
  return (
    <Tile span={2} minH={360}>
      <div className="acc-grid">
        <div>
          <Head tag="0.9 · ACCOUNTS" title="A window for each Google account." body="Open another dot! signed in to a different Gmail, from your picture menu. Each window keeps its own Analytics, level and Leaderboard spot; the title tells you whose it is." />
          <button onClick={() => setMenu((m) => !m)} className="flat" style={{ marginTop: 18 }}><UserRound size={15} /> {menu ? "Hide" : "Show"} the picture menu</button>
        </div>
        <div style={{ position: "relative", height: 330 }}>
          <motion.div initial={{ x: 0, y: 0, rotate: 0 }} whileInView={{ x: 0, y: 0, rotate: 2.5 }} viewport={{ once: true }} transition={{ duration: 1.2, ease: [0.22, 1, 0.36, 1] }}
            style={{ position: "absolute", width: "70%", top: 150, right: 0 }}>
            {mini("friend@gmail.com", "FR", "#22c55e", 3, "40 min")}
          </motion.div>
          <motion.div initial={{ x: 0, y: 0 }} whileInView={{ x: -6, y: -4 }} viewport={{ once: true }} style={{ position: "absolute", width: "72%", top: 0, left: 0, zIndex: 2 }}>
            {mini("you@gmail.com", "YOU", "#8b5cf6", 8, "2 h 15 min")}
            <AnimatePresence>
              {menu && (
                <motion.div initial={{ opacity: 0, y: -6, scale: 0.97 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, y: -6 }}
                  style={{ position: "absolute", left: 22, top: 130, width: 250, padding: 6, borderRadius: 12, background: "#232428", boxShadow: "0 20px 50px rgba(0,0,0,.6), inset 0 0 0 1px rgba(255,255,255,.08)", fontSize: 13 }}>
                  <div style={{ padding: "6px 10px 8px" }}><div style={{ fontWeight: 700 }}>You</div><div style={{ color: "var(--muted)", fontSize: 12 }}>you@gmail.com</div></div>
                  <div style={{ height: 1, background: "rgba(255,255,255,.08)", margin: "2px 0 6px" }} />
                  <div style={{ fontSize: 10.5, fontWeight: 800, letterSpacing: ".08em", color: "var(--faint)", padding: "2px 10px 4px" }}>OTHER ACCOUNTS</div>
                  <div style={{ display: "flex", alignItems: "center", gap: 8, padding: "7px 10px", borderRadius: 8, background: "rgba(255,255,255,.05)" }}>
                    <AppWindow size={14} color="#9b9aab" /> friend@gmail.com <span style={{ marginLeft: "auto", color: "var(--faint)", fontSize: 11 }}>open</span>
                  </div>
                  <div style={{ display: "flex", alignItems: "center", gap: 8, padding: "7px 10px" }}><Plus size={14} color="#9b9aab" /> New window for another account</div>
                </motion.div>
              )}
            </AnimatePresence>
          </motion.div>
        </div>
      </div>
    </Tile>
  );
}

// F key, and a badge that waits.
function Focus() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [phase, setPhase] = useState(0); // 0 writing, 1 focus on (badge waits), 2 focus off (badge in)
  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setPhase((p) => (p + 1) % 3), 2200);
    return () => clearInterval(t);
  }, [inView]);
  return (
    <Tile minH={360}>
      <Head tag="0.9 · FOCUS" title="Write without interruptions." body="Press F: the panels go, and badges and level-ups wait until you're done." />
      <div ref={ref} style={{ position: "relative", marginTop: 22, height: 170, borderRadius: 14, background: "#fbfbf9", overflow: "hidden" }}>
        <motion.div animate={{ scale: phase === 1 ? [1, 0.88, 1] : 1, boxShadow: phase === 1 ? "0 0 0 4px rgba(139,92,246,.35)" : "0 0 0 0 rgba(0,0,0,0)" }} transition={{ duration: 0.35 }}
          style={{ position: "absolute", right: 14, top: 14, width: 44, height: 44, borderRadius: 10, background: phase === 1 ? "var(--violet)" : "#e4e4e7", color: phase === 1 ? "#fff" : "#3f3f46",
            display: "grid", placeItems: "center", fontWeight: 800, fontSize: 20, borderBottom: "3px solid rgba(0,0,0,.2)" }}>F</motion.div>
        <div style={{ position: "absolute", left: 18, top: 22, fontFamily: "var(--font-caveat)", fontSize: 30, color: "#1c1c22", lineHeight: 1.2 }}>
          Revise chapter 4<br /><span style={{ color: "#2563eb" }}>→ recurrences</span>
        </div>
        <AnimatePresence>
          {phase === 1 && (
            <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} style={{ position: "absolute", left: 18, bottom: 14, fontSize: 12, color: "#7c3aed", fontWeight: 700 }}>
              ● Focus mode · 1 badge waiting
            </motion.div>
          )}
          {phase === 2 && (
            <motion.div initial={{ x: -260 }} animate={{ x: 0 }} exit={{ x: -260 }} transition={{ type: "spring", stiffness: 260, damping: 24 }}
              style={{ position: "absolute", left: 12, bottom: 12, display: "flex", alignItems: "center", gap: 10, padding: "8px 14px 8px 8px", borderRadius: 12, background: "#1e1f24", color: "#fff", boxShadow: "0 10px 30px rgba(0,0,0,.4)" }}>
              <span style={{ width: 32, height: 32, borderRadius: "50%", display: "grid", placeItems: "center", background: "radial-gradient(circle at 35% 30%, #fdba74, #f97316)" }}>🔥</span>
              <span><span style={{ display: "block", fontSize: 10, fontWeight: 800, color: "#fdba74", letterSpacing: ".08em" }}>BADGE UNLOCKED</span><b style={{ fontSize: 13 }}>On a roll</b></span>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </Tile>
  );
}

// One sync every 2 hours, only if something changed.
function Sync() {
  const marks = [
    { t: "start", on: false, label: "nothing sent" },
    { t: "2 h", on: true, label: "stats changed · 1 request" },
    { t: "4 h", on: false, label: "no change · nothing" },
    { t: "quit", on: true, label: "unsent stats · 1 request" },
  ];
  return (
    <Tile minH={330}>
      <Head tag="0.9 · SYNC" title="Quiet by default." body="Your progress syncs every 2 hours, only when it changed. Press Refresh any time." />
      <div style={{ position: "relative", marginTop: 26, paddingLeft: 22 }}>
        <div style={{ position: "absolute", left: 6, top: 6, bottom: 6, width: 2, background: "linear-gradient(var(--violet), transparent)" }} />
        {marks.map((m, i) => (
          <motion.div key={m.t} initial={{ opacity: 0, x: -10 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }} transition={{ delay: 0.15 * i }}
            style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 16, fontSize: 14 }}>
            <span style={{ position: "absolute", left: 0, width: 14, height: 14, borderRadius: "50%", background: m.on ? "var(--violet)" : "#2b2c33", boxShadow: m.on ? "0 0 12px var(--violet)" : undefined }} />
            <span className="mono" style={{ width: 44, color: "var(--muted)" }}>{m.t}</span>
            {m.on ? <Cloud size={15} color="#a78bfa" /> : <CloudOff size={15} color="#6c6b7b" />}
            <span style={{ color: m.on ? "var(--text)" : "var(--faint)" }}>{m.label}</span>
          </motion.div>
        ))}
      </div>
    </Tile>
  );
}

// Close the PDF: memory comes back.
function Memory() {
  const [closed, setClosed] = useState(false);
  const bars = [
    { label: "Page pictures (cache, up to)", open: 192, closed: 0, note: "freed 30 s after no window shows the PDF" },
    { label: "PDF engine", open: 98, closed: 18, note: "measured: 98 → 18 MB on a 129-page PDF" },
  ];
  return (
    <Tile span={2} minH={330}>
      <div className="acc-grid">
        <div>
          <Head tag="0.9.1 · MEMORY" title="Close a PDF, get the memory back." body="Before, a big PDF kept dot! heavy until you quit. Now its pages are freed once you leave it, and the PDF engine stops a minute later. Open it again and it's back in a fraction of a second." />
          <button className="btn btn-ghost" style={{ marginTop: 20, height: 42 }} onClick={() => setClosed((c) => !c)}>
            <FileX size={16} /> {closed ? "Open the PDF again" : "Close the PDF"}
          </button>
        </div>
        <div style={{ display: "grid", gap: 18, alignContent: "center" }}>
          {bars.map((b) => {
            const v = closed ? b.closed : b.open;
            return (
              <div key={b.label}>
                <div style={{ display: "flex", justifyContent: "space-between", fontSize: 14, marginBottom: 6 }}>
                  <span>{b.label}</span>
                  <motion.span key={v} initial={{ opacity: 0, y: -6 }} animate={{ opacity: 1, y: 0 }} className="mono" style={{ color: closed ? "var(--green)" : "var(--text)" }}>{v} MB</motion.span>
                </div>
                <div style={{ height: 12, borderRadius: 6, background: "#26272d", overflow: "hidden" }}>
                  <motion.div animate={{ width: `${(v / 200) * 100}%` }} transition={{ duration: closed ? 1.4 : 0.6, ease: [0.22, 1, 0.36, 1] }}
                    style={{ height: "100%", borderRadius: 6, background: closed ? "linear-gradient(90deg, #22c55e, #14b8a6)" : "var(--grad)" }} />
                </div>
                <div style={{ color: "var(--faint)", fontSize: 12, marginTop: 5 }}>{b.note}</div>
              </div>
            );
          })}
        </div>
      </div>
    </Tile>
  );
}

export default function WhatsNew() {
  return (
    <section id="new" className="section">
      <div className="wrap">
        <Reveal>
          <span className="eyebrow">What&apos;s new</span>
          <h2 className="h2">Made for long study sessions.</h2>
          <p className="lead">dot! on Android tablets, search everything with ⌘P, separate accounts per window, a focus mode that keeps pop-ups away, syncing that stays out of the way, and memory that comes back when you&apos;re done with a PDF.</p>
        </Reveal>
        <div className="new-grid" style={{ marginTop: 48 }}>
          <TabletTile />
          <Search />
          <Accounts />
          <Focus />
          <Sync />
          <Memory />
        </div>
      </div>
      <style>{`
        .new-grid { display: grid; grid-template-columns: repeat(3, minmax(0,1fr)); gap: 18px; }
        .acc-grid { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.2fr); gap: 26px; align-items: center; }
        @media (max-width: 1000px) { .new-grid { grid-template-columns: minmax(0,1fr); } .new-tile { grid-column: span 1 !important; } }
        @media (max-width: 640px) { .acc-grid { grid-template-columns: minmax(0,1fr); } }
        .cap { font-size: 11.5px; color: #9b9aab; background: #2e2f38; border-radius: 5px; padding: 2px 7px; }
        .caret { display: inline-block; width: 1.5px; height: 1.05em; margin-left: 1px; vertical-align: -2px; background: #ececf1; animation: blink 1s steps(1) infinite; }
        @keyframes blink { 50% { opacity: 0; } }
        @media (prefers-reduced-motion: reduce) { .caret { animation: none; } }
      `}</style>
    </section>
  );
}
