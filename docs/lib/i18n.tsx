"use client";

import { createContext, useContext, useEffect, useState } from "react";
import { Globe } from "lucide-react";
import { DICT } from "./dict";

export type LangCode = "en" | "es" | "fr" | "de" | "bn" | "hi" | "zh" | "ja" | "ko";

export const LANGUAGES: { code: LangCode; label: string; english: string }[] = [
  { code: "en", label: "English", english: "English" },
  { code: "es", label: "Español", english: "Spanish" },
  { code: "fr", label: "Français", english: "French" },
  { code: "de", label: "Deutsch", english: "German" },
  { code: "bn", label: "বাংলা", english: "Bengali" },
  { code: "hi", label: "हिन्दी", english: "Hindi" },
  { code: "zh", label: "中文", english: "Chinese" },
  { code: "ja", label: "日本語", english: "Japanese" },
  { code: "ko", label: "한국어", english: "Korean" },
];

export type SiteStrings = {
  nav: {
    useCases: string;
    features: string;
    whatsNew: string;
    analytics: string;
    leaderboard: string;
    performance: string;
    compare: string;
    download: string;
    downloadFull: string;
  };
  hero: {
    words: string[];
    highlight: string;
    leadPrefix: string;
    leadBold: string;
    leadSuffix: string;
    downloadFor: string;
    starGithub: string;
    liveHint: string;
  };
  useCases: {
    eyebrow: string;
    title: string;
    subtitle: string;
    cards: { title: string; body: string }[];
  };
  features: {
    eyebrow: string;
    title: string;
    subtitle: string;
  };
  whatsNew: {
    eyebrow: string;
    title: string;
    subtitle: string;
  };
  download: {
    titlePrefix: string;
    titleSuffix: string;
    subtitle: string;
  };
  footer: {
    tagline: string;
    languagesNote: string;
  };
};

const TRANSLATIONS: Record<LangCode, SiteStrings> = {
  en: {
    nav: {
      useCases: "Use cases",
      features: "Features",
      whatsNew: "What's new",
      analytics: "Analytics",
      leaderboard: "Leaderboard",
      performance: "Performance",
      compare: "Compare",
      download: "Download",
      downloadFull: "Download dot!",
    },
    hero: {
      words: ["Notes", "that", "feel", "like"],
      highlight: "real ink.",
      leadPrefix: "A free, offline canvas for ",
      leadBold: "notes, diagrams and PDFs",
      leadSuffix: " — no pen tablet needed.",
      downloadFor: "Download for",
      starGithub: "Star on GitHub",
      liveHint: "✍️ This page is live — draw on it with your mouse.",
    },
    useCases: {
      eyebrow: "Built for real work",
      title: "Whether you have a stylus or just a keyboard.",
      subtitle: "dot! adapts to how you work — from lecture halls and design reviews to quick daily notes.",
      cards: [
        { title: "Students & teachers", body: "Teach in a live room and watch notes appear as they happen. Type or write your lesson notes, then export them as a PDF for your class." },
        { title: "Developers & designers", body: "Sketch system design diagrams and flowcharts with shapes, sticky connectors and labels — then export them as PDF or SVG for your docs." },
        { title: "Teams & projects", body: "Open a live room for sprint planning or project discussion. Everyone writes on the same page in real time, each from their own computer." },
        { title: "No pen tablet?", body: "Everything works with a plain keyboard and mouse: typed notes and checklists, shape-based diagrams, pasted pictures, and clean PDF export." },
      ],
    },
    features: {
      eyebrow: "Everything inside",
      title: "Everything a notebook should do — without getting in your way.",
      subtitle: "Pens, shapes, PDFs, templates, 2D/3D graphs, 9 languages on demand, and zero clutter.",
    },
    whatsNew: {
      eyebrow: "What's new",
      title: "Shipping fast, every week.",
      subtitle: "Tables, liquid toolbars, 3D graphs, Chalk & Italic pens, a searchable User Guide, and 9 on-demand languages.",
    },
    download: {
      titlePrefix: "Get ",
      titleSuffix: " for your computer, tablet or phone.",
      subtitle: "Free, no ads, no account needed to write.",
    },
    footer: {
      tagline: "A fast, modern handwriting notebook. Free and open source, made by one developer who loves Xournal++.",
      languagesNote: "Available in 9 languages on demand.",
    },
  },
  es: {
    nav: {
      useCases: "Casos de uso",
      features: "Funciones",
      whatsNew: "Novedades",
      analytics: "Analíticas",
      leaderboard: "Clasificación",
      performance: "Rendimiento",
      compare: "Comparar",
      download: "Descargar",
      downloadFull: "Descargar dot!",
    },
    hero: {
      words: ["Notas", "que", "se", "sienten", "como"],
      highlight: "tinta real.",
      leadPrefix: "Un lienzo gratuito y sin conexión para ",
      leadBold: "notas, diagramas y PDFs",
      leadSuffix: " — sin necesidad de tableta gráfica.",
      downloadFor: "Descargar para",
      starGithub: "Estrella en GitHub",
      liveHint: "✍️ Esta página está viva — dibuja en ella con tu ratón.",
    },
    useCases: {
      eyebrow: "Hecho para el trabajo real",
      title: "Tanto si usas lápiz óptico como solo teclado.",
      subtitle: "dot! se adapta a tu forma de trabajar: desde aulas y revisiones de diseño hasta notas rápidas.",
      cards: [
        { title: "Estudiantes y profesores", body: "Enseña en una sala en vivo y mira las notas aparecer al instante. Escribe tus apuntes y expórtalos en PDF para tu clase." },
        { title: "Desarrolladores y diseñadores", body: "Dibuja diagramas de sistemas y flujos con formas, conectores y etiquetas, y expórtalos a PDF o SVG." },
        { title: "Equipos y proyectos", body: "Abre una sala en vivo para planificar sprints o debatir ideas. Todos escriben en la misma página en tiempo real." },
        { title: "¿Sin tableta gráfica?", body: "Todo funciona con teclado y ratón: texto y listas de tareas, diagramas con formas, imágenes pegadas y exportación limpia a PDF." },
      ],
    },
    features: {
      eyebrow: "Todo incluido",
      title: "Todo lo que un cuaderno debe hacer — sin estorbar.",
      subtitle: "Lápices, formas, PDFs, plantillas, gráficos 2D/3D, 9 idiomas bajo demanda y cero distracciones.",
    },
    whatsNew: {
      eyebrow: "Novedades",
      title: "Mejoras constantes cada semana.",
      subtitle: "Tablas, barra líquida, gráficos 3D, lápices Chalk e Italic, guía integrada y 9 idiomas bajo demanda.",
    },
    download: {
      titlePrefix: "Descarga ",
      titleSuffix: " para tu ordenador, tableta o móvil.",
      subtitle: "Gratis, sin anuncios y sin cuenta para empezar a escribir.",
    },
    footer: {
      tagline: "Un cuaderno de escritura a mano rápido y moderno. Libre y de código abierto.",
      languagesNote: "Disponible en 9 idiomas bajo demanda.",
    },
  },
  fr: {
    nav: {
      useCases: "Cas d'usage",
      features: "Fonctionnalités",
      whatsNew: "Nouveautés",
      analytics: "Statistiques",
      leaderboard: "Classement",
      performance: "Performance",
      compare: "Comparer",
      download: "Télécharger",
      downloadFull: "Télécharger dot!",
    },
    hero: {
      words: ["Des", "notes", "comme", "avec", "de"],
      highlight: "la vraie encre.",
      leadPrefix: "Un canevas gratuit et hors ligne pour ",
      leadBold: "notes, schémas et PDF",
      leadSuffix: " — sans tablette graphique requise.",
      downloadFor: "Télécharger pour",
      starGithub: "Étoile sur GitHub",
      liveHint: "✍️ Cette page est interactive — dessinez dessus avec votre souris.",
    },
    useCases: {
      eyebrow: "Conçu pour le travail réel",
      title: "Avec un stylet ou simplement un clavier.",
      subtitle: "dot! s'adapte à votre façon de travailler, des amphithéâtres aux revues d'architecture.",
      cards: [
        { title: "Étudiants et enseignants", body: "Animez une salle en direct et voyez les notes apparaître en temps réel, puis exportez-les en PDF." },
        { title: "Développeurs et designers", body: "Esquissez des diagrammes et organigrammes avec des connecteurs intelligents, puis exportez en PDF ou SVG." },
        { title: "Équipes et projets", body: "Ouvrez une salle en direct pour planifier vos sprints. Chacun écrit sur la même page en temps réel." },
        { title: "Pas de stylet ?", body: "Tout fonctionne au clavier et à la souris : texte formaté, listes, diagrammes, images collées et export PDF." },
      ],
    },
    features: {
      eyebrow: "Tout à l'intérieur",
      title: "Tout ce qu'un carnet doit faire — sans vous gêner.",
      subtitle: "Stylos, formes, PDF, modèles, graphes 2D/3D, 9 langues à la demande et zéro encombrement.",
    },
    whatsNew: {
      eyebrow: "Nouveautés",
      title: "Des nouveautés chaque semaine.",
      subtitle: "Tableaux, barre d'outils liquide, graphes 3D, stylos Chalk & Italic, guide intégré et 9 langues à la demande.",
    },
    download: {
      titlePrefix: "Obtenez ",
      titleSuffix: " pour votre ordinateur, tablette ou téléphone.",
      subtitle: "Gratuit, sans publicité, sans compte requis.",
    },
    footer: {
      tagline: "Un carnet d'écriture manuscrite rapide et moderne. Gratuit et open source.",
      languagesNote: "Disponible en 9 langues à la demande.",
    },
  },
  de: {
    nav: {
      useCases: "Einsatzbereiche",
      features: "Funktionen",
      whatsNew: "Neuheiten",
      analytics: "Analysen",
      leaderboard: "Bestenliste",
      performance: "Leistung",
      compare: "Vergleich",
      download: "Download",
      downloadFull: "dot! laden",
    },
    hero: {
      words: ["Notizen", "wie", "mit"],
      highlight: "echter Tinte.",
      leadPrefix: "Eine kostenlose Offline-Leinwand für ",
      leadBold: "Notizen, Diagramme und PDFs",
      leadSuffix: " — ganz ohne Grafiktablett.",
      downloadFor: "Download für",
      starGithub: "Stern auf GitHub",
      liveHint: "✍️ Diese Seite ist live — zeichne einfach mit der Maus.",
    },
    useCases: {
      eyebrow: "Für echte Arbeit gebaut",
      title: "Egal ob mit Stift oder nur mit Tastatur.",
      subtitle: "dot! passt sich deinem Alltag an — vom Hörsaal über System-Design bis zu schnellen Tagesnotizen.",
      cards: [
        { title: "Studierende & Lehrende", body: "Unterrichte im Live-Raum und exportiere deine Mitschriften direkt als sauberes PDF für den Kurs." },
        { title: "Entwickler & Designer", body: "Skizziere Systemdiagramme und Flowcharts mit smarten Verbindern und exportiere sie als PDF oder SVG." },
        { title: "Teams & Projekte", body: "Öffne einen Live-Raum für Sprint-Planung oder Meetings. Alle schreiben gleichzeitig auf derselben Seite." },
        { title: "Kein Stift-Tablett?", body: "Alles funktioniert mit Maus und Tastatur: Text, Checklisten, Formen, Bilder und sauberer PDF-Export." },
      ],
    },
    features: {
      eyebrow: "Alles drin",
      title: "Alles, was ein Notizbuch können muss — ohne Ballast.",
      subtitle: "Stifte, Formen, PDFs, Vorlagen, 2D/3D-Graphen, 9 Sprachen auf Abruf und null Ablenkung.",
    },
    whatsNew: {
      eyebrow: "Neuheiten",
      title: "Jede Woche neue Funktionen.",
      subtitle: "Tabellen, schwebende Leiste, 3D-Graphen, Chalk- & Italic-Stifte, durchsuchbares Handbuch und 9 Sprachen.",
    },
    download: {
      titlePrefix: "Hol dir ",
      titleSuffix: " für Computer, Tablet oder Smartphone.",
      subtitle: "Kostenlos, werbefrei, ohne Konto.",
    },
    footer: {
      tagline: "Ein schnelles, modernes Handschrift-Notizbuch. Kostenlos und Open Source.",
      languagesNote: "In 9 Sprachen auf Abruf verfügbar.",
    },
  },
  bn: {
    nav: {
      useCases: "ব্যবহার",
      features: "বৈশিষ্ট্য",
      whatsNew: "নতুন কী",
      analytics: "অ্যানালিটিক্স",
      leaderboard: "লিডারবোর্ড",
      performance: "পারফরম্যান্স",
      compare: "তুলনা",
      download: "ডাউনলোড",
      downloadFull: "dot! ডাউনলোড",
    },
    hero: {
      words: ["লেখা", "যেন", "আসল"],
      highlight: "কালির অনুভূতি।",
      leadPrefix: "বিনামূল্যে, সম্পূর্ণ অফলাইন ক্যানভাস — ",
      leadBold: "নোট, ডায়াগ্রাম ও PDF-এর জন্য",
      leadSuffix: " — পেন ট্যাবলেট ছাড়াই।",
      downloadFor: "ডাউনলোড করুন",
      starGithub: "GitHub-এ স্টার দিন",
      liveHint: "✍️ এই পেজটি লাইভ — মাউস দিয়ে এঁকে দেখুন।",
    },
    useCases: {
      eyebrow: "বাস্তব কাজের জন্য তৈরি",
      title: "স্টাইলাস থাকুক বা শুধুই কিবোর্ড।",
      subtitle: "ক্লাসরুম, ডিজাইন রিভিউ বা দৈনন্দিন নোট—সবকিছুর সাথেই মানিয়ে নেয় dot!।",
      cards: [
        { title: "শিক্ষার্থী ও শিক্ষক", body: "লাইভ রুমে ক্লাস নিন, নোট লিখুন এবং ক্লাসের জন্য PDF হিসেবে এক্সপোর্ট করুন।" },
        { title: "ডেভেলপার ও ডিজাইনার", body: "স্মার্ট কানেক্টর দিয়ে সিস্টেম ডায়াগ্রাম আঁকুন এবং PDF বা SVG হিসেবে এক্সপোর্ট করুন।" },
        { title: "টিম ও প্রজেক্ট", body: "স্প্রিন্ট প্ল্যানিং বা আলোচনার জন্য লাইভ রুম খুলুন—সবাই রিয়েল-টাইমে একসাথে লিখুন।" },
        { title: "পেন ট্যাবলেট নেই?", body: "সাধারণ কিবোর্ড ও মাউস দিয়েই টেক্সট, চেকলিস্ট, ডায়াগ্রাম ও PDF এক্সপোর্ট করা যায়।" },
      ],
    },
    features: {
      eyebrow: "ভেতরে যা যা আছে",
      title: "একটি নোটবুকে যা প্রয়োজন—সবই আছে, কোনো বাড়তি ঝামেলা ছাড়া।",
      subtitle: "কলম, শেপ, PDF, টেমপ্লেট, 2D/3D গ্রাফ এবং অন-ডিমান্ড ৯টি ভাষা।",
    },
    whatsNew: {
      eyebrow: "নতুন কী",
      title: "প্রতি সপ্তাহেই নতুন আপডেট।",
      subtitle: "টেবিল, লিকুইড টুলবার, 3D গ্রাফ, Chalk ও Italic পেন, সার্চযোগ্য গাইড এবং ৯টি ভাষা।",
    },
    download: {
      titlePrefix: "আপনার ডিভাইসের জন্য ",
      titleSuffix: " ডাউনলোড করুন।",
      subtitle: "বিনামূল্যে, বিজ্ঞাপনমুক্ত, কোনো অ্যাকাউন্ট ছাড়াই।",
    },
    footer: {
      tagline: "দ্রুত ও আধুনিক হাতে লেখার নোটবুক। ফ্রি এবং ওপেন সোর্স।",
      languagesNote: "অন-ডিমান্ড ৯টি ভাষায় উপলব্ধ।",
    },
  },
  hi: {
    nav: {
      useCases: "उपयोग",
      features: "विशेषताएँ",
      whatsNew: "नया क्या है",
      analytics: "एनालिटिक्स",
      leaderboard: "लीडरबोर्ड",
      performance: "परफ़ॉर्मेंस",
      compare: "तुलना",
      download: "डाउनलोड",
      downloadFull: "dot! डाउनलोड करें",
    },
    hero: {
      words: ["नोट्स", "जो", "दें", "असली"],
      highlight: "स्याही जैसा एहसास।",
      leadPrefix: "मुफ़्त, ऑफ़लाइन कैनवास — ",
      leadBold: "नोट्स, डायग्राम और PDF के लिए",
      leadSuffix: " — बिना पेन टैबलेट के।",
      downloadFor: "डाउनलोड करें",
      starGithub: "GitHub पर स्टार दें",
      liveHint: "✍️ यह पेज लाइव है — माउस से लिखकर देखें।",
    },
    useCases: {
      eyebrow: "असली काम के लिए बना",
      title: "चाहे स्टाइलस हो या सिर्फ़ कीबोर्ड।",
      subtitle: "क्लासरूम से लेकर डिज़ाइन रिव्यू और रोज़मर्रा के नोट्स तक, dot! हर जगह फ़िट बैठता है।",
      cards: [
        { title: "छात्र और शिक्षक", body: "लाइव रूम में पढ़ाएँ, नोट्स बनाएँ और कक्षा के लिए PDF में एक्सपोर्ट करें।" },
        { title: "डेवलपर्स और डिज़ाइनर्स", body: "स्मार्ट कनेक्टर्स के साथ सिस्टम डायग्राम बनाएँ और PDF या SVG में एक्सपोर्ट करें।" },
        { title: "टीम और प्रोजेक्ट्स", body: "स्प्रिंट प्लानिंग के लिए लाइव रूम खोलें—सब लोग एक ही पेज पर रियल-टाइम लिखें।" },
        { title: "पेन टैबलेट नहीं है?", body: "साधारण कीबोर्ड और माउस से टाइपिंग, चेकलिस्ट, डायग्राम और PDF एक्सपोर्ट सब काम करता है।" },
      ],
    },
    features: {
      eyebrow: "अंदर क्या-क्या है",
      title: "एक नोटबुक में जो होना चाहिए—सब कुछ, बिना किसी रुकावट के।",
      subtitle: "पेन, शेप्स, PDF, टेम्पलेट्स, 2D/3D ग्राफ़ और 9 भाषाएँ ऑन-डिमांड।",
    },
    whatsNew: {
      eyebrow: "नया क्या है",
      title: "हर हफ़्ते तेज़ अपडेट्स।",
      subtitle: "टेबल्स, लिक्विड टूलबार, 3D ग्राफ़, Chalk व Italic पेन, यूज़र गाइड और 9 भाषाएँ।",
    },
    download: {
      titlePrefix: "अपने कंप्यूटर, टैबलेट या फ़ोन के लिए ",
      titleSuffix: " पाएँ।",
      subtitle: "मुफ़्त, बिना विज्ञापन, बिना अकाउंट के।",
    },
    footer: {
      tagline: "तेज़ और आधुनिक हैंडराइटिंग नोटबुक। मुफ़्त और ओपन सोर्स।",
      languagesNote: "ऑन-डिमांड 9 भाषाओं में उपलब्ध।",
    },
  },
  zh: {
    nav: {
      useCases: "使用场景",
      features: "核心功能",
      whatsNew: "最新动态",
      analytics: "统计",
      leaderboard: "排行榜",
      performance: "性能",
      compare: "对比",
      download: "下载",
      downloadFull: "下载 dot!",
    },
    hero: {
      words: ["宛如", "真实墨水的"],
      highlight: "手写笔记。",
      leadPrefix: "免费、离线的画布，专为",
      leadBold: "笔记、图表与 PDF 批注",
      leadSuffix: "打造 — 无需数位板。",
      downloadFor: "下载版本：",
      starGithub: "在 GitHub 点星",
      liveHint: "✍️ 此页面可直接书写 — 用鼠标在上面画一画试试。",
    },
    useCases: {
      eyebrow: "为真实工作打造",
      title: "无论你有手写笔，还是只有键盘。",
      subtitle: "从课堂讲义、架构评审到日常速记，dot! 都能顺手应对。",
      cards: [
        { title: "学生与教师", body: "在实时房间中授课，笔记即时呈现，课后一键导出为 PDF 分享。" },
        { title: "开发者与设计师", body: "用形状、智能连接线与标签绘制系统架构图，并导出为 PDF 或 SVG。" },
        { title: "团队与项目", body: "开启实时协作房间进行迭代规划，每个人都在同一页上实时书写。" },
        { title: "没有数位板？", body: "仅用键盘和鼠标也能完成文本排版、待办清单、流程图和 PDF 导出。" },
      ],
    },
    features: {
      eyebrow: "全部功能",
      title: "笔记本该有的一切 — 绝不打扰你的思路。",
      subtitle: "多种笔刷、图形、PDF、模板、2D/3D 图像以及按需下载的 9 种语言。",
    },
    whatsNew: {
      eyebrow: "最新动态",
      title: "每周持续快速迭代。",
      subtitle: "表格、液态工具栏、3D 图像、粉笔与斜体笔、可搜索指南以及 9 种语言包。",
    },
    download: {
      titlePrefix: "获取适用于你设备的 ",
      titleSuffix: "。",
      subtitle: "完全免费、无广告、无需注册账号。",
    },
    footer: {
      tagline: "快速、现代的手写笔记本。免费且开源。",
      languagesNote: "支持 9 种语言按需下载。",
    },
  },
  ja: {
    nav: {
      useCases: "活用シーン",
      features: "主な機能",
      whatsNew: "新機能",
      analytics: "統計",
      leaderboard: "ランキング",
      performance: "性能",
      compare: "比較",
      download: "ダウンロード",
      downloadFull: "dot! をダウンロード",
    },
    hero: {
      words: ["本物のインクのような"],
      highlight: "書き心地。",
      leadPrefix: "無料でオフライン対応のキャンバス — ",
      leadBold: "ノート、図解、PDF 注釈に",
      leadSuffix: " — ペンタブ不要。",
      downloadFor: "ダウンロード：",
      starGithub: "GitHub でスター",
      liveHint: "✍️ このページはライブです — マウスで自由に描いてみてください。",
    },
    useCases: {
      eyebrow: "実践のために設計",
      title: "スタイラスでも、キーボードだけでも。",
      subtitle: "講義ノートから設計レビュー、日々のメモまで、あなたのスタイルに馴染みます。",
      cards: [
        { title: "学生・教員", body: "ライブルームでリアルタイムに授業を進め、そのまま PDF としてクラスに配布できます。" },
        { title: "開発者・デザイナー", body: "スマートコネクタでシステム図やフローチャートを描き、PDF や SVG で書き出せます。" },
        { title: "チーム・プロジェクト", body: "ライブルームを開いてスプリント計画や議論を同じページ上で同時編集できます。" },
        { title: "ペンタブがなくても", body: "キーボードとマウスだけで、テキスト、チェックリスト、図解、PDF 書き出しが完結します。" },
      ],
    },
    features: {
      eyebrow: "すべてをひとつに",
      title: "ノートに必要なすべてを — 邪魔にならない形で。",
      subtitle: "ペン、図形、PDF、テンプレート、2D/3D グラフ、そしてオンデマンドの 9 言語対応。",
    },
    whatsNew: {
      eyebrow: "新機能",
      title: "毎週アップデート中。",
      subtitle: "表、リキッドツールバー、3D グラフ、Chalk・Italic ペン、検索できるガイド、9 言語対応。",
    },
    download: {
      titlePrefix: "あなたの端末向けに ",
      titleSuffix: " を入手。",
      subtitle: "無料・広告なし・アカウント不要ですぐ書けます。",
    },
    footer: {
      tagline: "高速でモダンな手書きノートアプリ。無料・オープンソース。",
      languagesNote: "9 言語のオンデマンドパックに対応。",
    },
  },
  ko: {
    nav: {
      useCases: "활용 사례",
      features: "주요 기능",
      whatsNew: "새 기능",
      analytics: "분석",
      leaderboard: "리더보드",
      performance: "성능",
      compare: "비교",
      download: "다운로드",
      downloadFull: "dot! 다운로드",
    },
    hero: {
      words: ["진짜", "잉크", "같은"],
      highlight: "필기감.",
      leadPrefix: "무료 오프라인 캔버스 — ",
      leadBold: "필기, 다이어그램, PDF 주석을 위해",
      leadSuffix: " — 펜 태블릿 없이도.",
      downloadFor: "다운로드:",
      starGithub: "GitHub 스타",
      liveHint: "✍️ 이 페이지는 라이브입니다 — 마우스로 직접 그려보세요.",
    },
    useCases: {
      eyebrow: "실전을 위한 설계",
      title: "스타일러스가 있든, 키보드만 있든.",
      subtitle: "강의실과 설계 리뷰부터 가벼운 일상 메모까지, dot!이 작업 방식에 맞춰집니다.",
      cards: [
        { title: "학생 및 교사", body: "라이브 룸에서 실시간으로 필기하며 수업하고, 그대로 PDF로 내보내 공유하세요." },
        { title: "개발자 및 디자이너", body: "스마트 커넥터로 시스템 다이어그램을 그리고 PDF나 SVG로 내보낼 수 있습니다." },
        { title: "팀 및 프로젝트", body: "라이브 룸을 열어 각자의 컴퓨터에서 같은 페이지에 실시간으로 함께 작성하세요." },
        { title: "펜 태블릿이 없나요?", body: "일반 키보드와 마우스만으로도 텍스트, 체크리스트, 도형 다이어그램, PDF 내보내기가 가능합니다." },
      ],
    },
    features: {
      eyebrow: "모든 기능",
      title: "노트에 필요한 모든 것 — 방해는 없이.",
      subtitle: "펜, 도형, PDF, 템플릿, 2D/3D 그래프, 그리고 온디맨드 9개 언어 지원.",
    },
    whatsNew: {
      eyebrow: "새 기능",
      title: "매주 빠르게 발전합니다.",
      subtitle: "표, 리퀴드 툴바, 3D 그래프, Chalk & Italic 펜, 검색 가능한 가이드, 9개 언어 팩.",
    },
    download: {
      titlePrefix: "내 기기에 맞는 ",
      titleSuffix: " 를 받아보세요.",
      subtitle: "무료, 광고 없음, 계정 없이 바로 필기 시작.",
    },
    footer: {
      tagline: "빠르고 현대적인 필기 노트북. 무료 오픈 소스.",
      languagesNote: "9개 언어 온디맨드 팩 지원.",
    },
  },
};

type LangCtx = {
  lang: LangCode;
  setLang: (l: LangCode) => void;
  t: SiteStrings;
  tr: (en: string) => string;
};

const Ctx = createContext<LangCtx>({
  lang: "en",
  setLang: () => {},
  t: TRANSLATIONS.en,
  tr: (en) => en,
});

const STORAGE_KEY = "dot-site-lang";

export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [lang, setLangState] = useState<LangCode>("en");

  useEffect(() => {
    try {
      const saved = window.localStorage.getItem(STORAGE_KEY) as LangCode | null;
      if (saved && saved in TRANSLATIONS) {
        setLangState(saved);
        document.documentElement.lang = saved;
      }
    } catch {
      // ignore storage errors
    }
  }, []);

  const setLang = (next: LangCode) => {
    setLangState(next);
    try {
      window.localStorage.setItem(STORAGE_KEY, next);
    } catch {
      // ignore storage errors
    }
    if (typeof document !== "undefined") {
      document.documentElement.lang = next;
    }
  };

  const tr = (en: string) => (lang === "en" ? en : (DICT[lang]?.[en] ?? en));

  return <Ctx.Provider value={{ lang, setLang, t: TRANSLATIONS[lang], tr }}>{children}</Ctx.Provider>;
}

export function useLang() {
  return useContext(Ctx);
}

/** Compact language selector for Nav and opening Hero bar */
export function LanguageBar({ compact = false }: { compact?: boolean }) {
  const { lang, setLang } = useLang();

  if (compact) {
    return (
      <label
        style={{
          display: "inline-flex",
          alignItems: "center",
          gap: 6,
          padding: "5px 10px",
          borderRadius: 999,
          border: "1px solid var(--line)",
          background: "rgba(255,255,255,0.03)",
          color: "var(--text)",
          fontSize: 12.5,
          cursor: "pointer",
        }}
        title="Language"
      >
        <Globe size={14} style={{ color: "var(--violet-2)", flexShrink: 0 }} />
        <select
          aria-label="Select language"
          value={lang}
          onChange={(e) => setLang(e.target.value as LangCode)}
          style={{
            background: "transparent",
            color: "var(--text)",
            border: "none",
            outline: "none",
            fontSize: 12.5,
            fontWeight: 600,
            cursor: "pointer",
          }}
        >
          {LANGUAGES.map((l) => (
            <option key={l.code} value={l.code} style={{ background: "#141418", color: "#fff" }}>
              {l.label}
            </option>
          ))}
        </select>
      </label>
    );
  }

  return (
    <div
      style={{
        display: "inline-flex",
        alignItems: "center",
        flexWrap: "wrap",
        justifyContent: "center",
        gap: 4,
        padding: "5px 8px",
        borderRadius: 999,
        border: "1px solid rgba(255,255,255,0.1)",
        background: "rgba(18,18,22,0.72)",
        backdropFilter: "blur(10px)",
        pointerEvents: "auto",
      }}
      role="group"
      aria-label="Language selector"
    >
      <Globe size={13} style={{ color: "var(--violet-2)", margin: "0 4px 0 4px" }} />
      {LANGUAGES.map((l) => {
        const active = l.code === lang;
        return (
          <button
            key={l.code}
            type="button"
            onClick={() => setLang(l.code)}
            title={l.english}
            style={{
              border: "none",
              borderRadius: 999,
              padding: "3px 9px",
              fontSize: 12,
              fontWeight: active ? 700 : 500,
              cursor: "pointer",
              background: active ? "var(--violet)" : "transparent",
              color: active ? "#fff" : "var(--muted)",
              transition: "background .15s, color .15s",
            }}
          >
            {l.label}
          </button>
        );
      })}
    </div>
  );
}
