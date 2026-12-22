// Package i18n provides the app's small, self-contained localization layer.
// English source strings are used as keys, so adding a translation never
// requires changing the UI code that displays them.
package i18n

import "sync"

// Language is a supported app language.
type Language string

const (
	English Language = "en"
	Hindi   Language = "hi"
	French  Language = "fr"
)

var current = struct {
	sync.RWMutex
	lang Language
}{lang: English}

// Supported returns the languages offered by the app, in display order.
func Supported() []Language { return []Language{English, Hindi, French} }

// Valid reports whether lang is supported.
func Valid(lang Language) bool {
	for _, supported := range Supported() {
		if lang == supported {
			return true
		}
	}
	return false
}

// Parse converts a saved language value, defaulting to English.
func Parse(value string) Language {
	lang := Language(value)
	if !Valid(lang) {
		return English
	}
	return lang
}

// Init sets the process-wide language from a saved preference.
func Init(value string) { Set(Parse(value)) }

// Set changes the process-wide language.
func Set(lang Language) {
	if !Valid(lang) {
		lang = English
	}
	current.Lock()
	current.lang = lang
	current.Unlock()
}

// Current returns the active language.
func Current() Language {
	current.RLock()
	defer current.RUnlock()
	return current.lang
}

// Name returns the language's native name for selectors.
func Name(lang Language) string {
	switch lang {
	case Hindi:
		return "हिन्दी"
	case French:
		return "Français"
	default:
		return "English"
	}
}

// T translates a UI string. English is the fallback for missing translations.
func T(s string) string { return TFor(Current(), s) }

// TFor translates a UI string for a specific language. It is useful when a
// native menu still shows a title from the previously selected language.
func TFor(lang Language, s string) string {
	if !Valid(lang) || lang == English || s == "" {
		return s
	}
	if translated := dictionaries[lang][s]; translated != "" {
		return translated
	}
	return s
}

var dictionaries = map[Language]map[string]string{
	Hindi: {
		"Settings":   "सेटिंग्स",
		"Home":       "होम",
		"Notebooks":  "नोटबुक",
		"Account":    "खाता",
		"Appearance": "रूप-रंग",
		"Writing":    "लेखन",
		"Language":   "भाषा",
		"Choose the language used throughout dot!.": "dot! में इस्तेमाल होने वाली भाषा चुनें।",
		"Sign in":                       "साइन इन करें",
		"Sign out":                      "साइन आउट करें",
		"Sign in with Google":           "Google से साइन इन करें",
		"Skip":                          "छोड़ें",
		"Skip all":                      "सभी छोड़ें",
		"Skip for now":                  "अभी के लिए छोड़ें",
		"Next":                          "अगला",
		"Back":                          "पीछे",
		"Got it":                        "समझ गया",
		"Get started":                   "शुरू करें",
		"Start writing":                 "लेखन शुरू करें",
		"Close":                         "बंद करें",
		"Open":                          "खोलें",
		"New notebook":                  "नई नोटबुक",
		"Templates":                     "टेम्पलेट",
		"Live rooms":                    "लाइव रूम",
		"Google account":                "Google खाता",
		"Optional":                      "वैकल्पिक",
		"Welcome to dot!":               "dot! में आपका स्वागत है",
		"A fresh space for your ideas.": "आपके विचारों के लिए एक नई जगह।",
		"Welcome to dot! on macOS":      "macOS पर dot! में आपका स्वागत है",
		"Your notebooks, writing tools, and live rooms—ready on your Mac.": "आपके नोटबुक, लेखन टूल और लाइव रूम—आपके Mac पर तैयार।",
		"Welcome to dot! on Windows":                                       "Windows पर dot! में आपका स्वागत है",
		"Your notebooks, writing tools, and live rooms—ready on your PC.":  "आपके नोटबुक, लेखन टूल और लाइव रूम—आपके PC पर तैयार।",
		"Your notebooks, writing tools, and live rooms—ready to go.":       "आपके नोटबुक, लेखन टूल और लाइव रूम—तैयार हैं।",
		"Write":                "लिखें",
		"Organize":             "व्यवस्थित करें",
		"Collaborate":          "सहयोग करें",
		"Write without limits": "सीमा के बिना लिखें",
		"A pen, a highlighter, and a blank page—your ideas start here.": "एक पेन, हाईलाइटर और खाली पेज—यहाँ से आपके विचार शुरू होते हैं।",
		"Shapes & diagrams": "शेप और डायग्राम",
		"Turn thoughts into boxes, arrows, and connected ideas.":             "विचारों को बॉक्स, एरो और जुड़े हुए आइडिया में बदलें।",
		"Every notebook in its place":                                        "हर नोटबुक अपनी जगह पर",
		"Organize pages, folders, and templates without losing the flow.":    "पेज, फोल्डर और टेम्पलेट व्यवस्थित करें, बिना प्रवाह तोड़े।",
		"Create together, live":                                              "साथ मिलकर लाइव बनाएं",
		"Share a room, see cursors move, and write together in real time.":   "रूम शेयर करें, कर्सर की हलचल देखें और रीयल टाइम में साथ लिखें।",
		"Your canvas is ready. Start writing whenever inspiration strikes.":  "आपका कैनवास तैयार है। जब भी प्रेरणा मिले, लिखना शुरू करें।",
		"Watch the animated writing tour again.":                             "एनिमेटेड लेखन टूर फिर देखें।",
		"Write. Organize. Collaborate.":                                      "लिखें। व्यवस्थित करें। सहयोग करें。",
		"Continue":                                                           "जारी रखें",
		"Replay intro":                                                       "इंट्रो फिर चलाएं",
		"Choose your language":                                               "अपनी भाषा चुनें",
		"Select the language for dot!. You can change it later in Settings.": "dot! के लिए भाषा चुनें। आप इसे बाद में सेटिंग्स में बदल सकते हैं।",
		"Write and draw":                                                     "लिखें और बनाएं",
		"Use pens, highlighters, shapes, text, pages and templates to capture your ideas.": "अपने विचारों को रिकॉर्ड करने के लिए पेन, हाईलाइटर, शेप, टेक्स्ट, पेज और टेम्पलेट का उपयोग करें।",
		"Home and live rooms": "होम और लाइव रूम",
		"Find your notebooks at Home, or collaborate in a live room with others.": "होम पर अपनी नोटबुक खोजें, या दूसरों के साथ लाइव रूम में सहयोग करें।",
		"Google account (optional)": "Google खाता (वैकल्पिक)",
		"Sign in with Google to keep your progress across devices, or skip for now. dot! works fully offline.": "डिवाइसों पर अपनी प्रगति रखने के लिए Google से साइन इन करें, या अभी के लिए छोड़ें। dot! पूरी तरह ऑफलाइन काम करता है।",
		"You're set": "आप तैयार हैं",
		"Start writing. You can replay the tour anytime from Settings.": "लेखन शुरू करें। आप सेटिंग्स से कभी भी टूर दोबारा देख सकते हैं।",
		"Search":             "खोजें",
		"Save":               "सहेजें",
		"Export":             "एक्सपोर्ट",
		"Undo":               "पूर्ववत",
		"Redo":               "फिर से करें",
		"Pages":              "पेज",
		"Tools":              "टूल",
		"View":               "दृश्य",
		"Edit":               "संपादन",
		"File":               "फ़ाइल",
		"Window":             "विंडो",
		"Help":               "सहायता",
		"About":              "परिचय",
		"Theme":              "थीम",
		"Dark":               "डार्क",
		"Light":              "लाइट",
		"Reset settings":     "सेटिंग्स रीसेट करें",
		"Keyboard shortcuts": "कीबोर्ड शॉर्टकट",
		"Tour of Home":       "होम का टूर",
		"Profile picture":    "प्रोफ़ाइल चित्र",
		"Notifications":      "सूचनाएं",
		"Your data":          "आपका डेटा",
	},
	French: {
		"Settings":   "Paramètres",
		"Home":       "Accueil",
		"Notebooks":  "Carnets",
		"Account":    "Compte",
		"Appearance": "Apparence",
		"Writing":    "Écriture",
		"Language":   "Langue",
		"Choose the language used throughout dot!.": "Choisissez la langue utilisée dans dot!.",
		"Sign in":                       "Se connecter",
		"Sign out":                      "Se déconnecter",
		"Sign in with Google":           "Se connecter avec Google",
		"Skip":                          "Ignorer",
		"Skip all":                      "Tout ignorer",
		"Skip for now":                  "Ignorer pour le moment",
		"Next":                          "Suivant",
		"Back":                          "Retour",
		"Got it":                        "Compris",
		"Get started":                   "Commencer",
		"Start writing":                 "Commencer à écrire",
		"Close":                         "Fermer",
		"Open":                          "Ouvrir",
		"New notebook":                  "Nouveau carnet",
		"Templates":                     "Modèles",
		"Live rooms":                    "Salons en direct",
		"Google account":                "Compte Google",
		"Optional":                      "Facultatif",
		"Welcome to dot!":               "Bienvenue sur dot!",
		"A fresh space for your ideas.": "Un nouvel espace pour vos idées.",
		"Welcome to dot! on macOS":      "Bienvenue sur dot! sur macOS",
		"Your notebooks, writing tools, and live rooms—ready on your Mac.": "Vos carnets, outils d’écriture et salons en direct—prêts sur votre Mac.",
		"Welcome to dot! on Windows":                                       "Bienvenue sur dot! sur Windows",
		"Your notebooks, writing tools, and live rooms—ready on your PC.":  "Vos carnets, outils d’écriture et salons en direct—prêts sur votre PC.",
		"Your notebooks, writing tools, and live rooms—ready to go.":       "Vos carnets, outils d’écriture et salons en direct—prêts à l’emploi.",
		"Write":                "Écrivez",
		"Organize":             "Organisez",
		"Collaborate":          "Collaborez",
		"Write without limits": "Écrivez sans limites",
		"A pen, a highlighter, and a blank page—your ideas start here.": "Un stylo, un surligneur et une page blanche—vos idées commencent ici.",
		"Shapes & diagrams": "Formes et diagrammes",
		"Turn thoughts into boxes, arrows, and connected ideas.":             "Transformez vos pensées en cases, flèches et idées connectées.",
		"Every notebook in its place":                                        "Chaque carnet à sa place",
		"Organize pages, folders, and templates without losing the flow.":    "Organisez pages, dossiers et modèles sans rompre votre élan.",
		"Create together, live":                                              "Créez ensemble, en direct",
		"Share a room, see cursors move, and write together in real time.":   "Partagez un salon, regardez les curseurs bouger et écrivez en temps réel.",
		"Your canvas is ready. Start writing whenever inspiration strikes.":  "Votre toile est prête. Écrivez dès que l’inspiration vous vient.",
		"Watch the animated writing tour again.":                             "Revoir la visite animée de l’écriture.",
		"Write. Organize. Collaborate.":                                      "Écrivez. Organisez. Collaborez.",
		"Continue":                                                           "Continuer",
		"Replay intro":                                                       "Rejouer l’introduction",
		"Choose your language":                                               "Choisissez votre langue",
		"Select the language for dot!. You can change it later in Settings.": "Sélectionnez la langue de dot!. Vous pourrez la modifier plus tard dans les paramètres.",
		"Write and draw":                                                     "Écrire et dessiner",
		"Use pens, highlighters, shapes, text, pages and templates to capture your ideas.": "Utilisez les stylos, surligneurs, formes, textes, pages et modèles pour capturer vos idées.",
		"Home and live rooms": "Accueil et salons en direct",
		"Find your notebooks at Home, or collaborate in a live room with others.": "Retrouvez vos carnets dans l’accueil ou collaborez dans un salon en direct.",
		"Google account (optional)": "Compte Google (facultatif)",
		"Sign in with Google to keep your progress across devices, or skip for now. dot! works fully offline.": "Connectez-vous avec Google pour conserver votre progression sur vos appareils, ou ignorez pour le moment. dot! fonctionne entièrement hors ligne.",
		"You're set": "Vous êtes prêt",
		"Start writing. You can replay the tour anytime from Settings.": "Commencez à écrire. Vous pouvez rejouer la visite à tout moment dans les paramètres.",
		"Search":             "Rechercher",
		"Save":               "Enregistrer",
		"Export":             "Exporter",
		"Undo":               "Annuler",
		"Redo":               "Rétablir",
		"Pages":              "Pages",
		"Tools":              "Outils",
		"View":               "Affichage",
		"Edit":               "Édition",
		"File":               "Fichier",
		"Window":             "Fenêtre",
		"Help":               "Aide",
		"About":              "À propos",
		"Theme":              "Thème",
		"Dark":               "Sombre",
		"Light":              "Clair",
		"Reset settings":     "Réinitialiser les paramètres",
		"Keyboard shortcuts": "Raccourcis clavier",
		"Tour of Home":       "Visite de l’accueil",
		"Profile picture":    "Photo de profil",
		"Notifications":      "Notifications",
		"Your data":          "Vos données",
	},
}
