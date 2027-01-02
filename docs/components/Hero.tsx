"use client";

import { motion } from "motion/react";
import { Download } from "lucide-react";
import BlankCanvas from "./BlankCanvas";
import HeroIntro from "./HeroIntro";
import { DOWNLOADS, PRODUCT_HUNT, REPO } from "@/lib/data";
import { LanguageBar, useLang } from "@/lib/i18n";
import { GithubIcon, useOS } from "./ui";

export default function Hero() {
  const os = useOS();
  const { t } = useLang();
  const best = DOWNLOADS.find((d) => d.os === (os ?? "mac")) ?? DOWNLOADS[0];

  return (
    <header style={{ position: "relative", minHeight: "100svh", overflow: "hidden" }}>
      {/* The blank dot! page — writable with a mouse or pen */}
      <BlankCanvas />

      {/* Headline + CTA float above the page; clicks pass through to the canvas */}
      <div
        style={{
          position: "absolute", inset: 0, zIndex: 2, pointerEvents: "none",
          display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", textAlign: "center",
          padding: "96px 16px 140px",
        }}
      >
        {/* one soft glow for depth */}
        <div
          aria-hidden
          style={{
            position: "absolute", inset: 0, pointerEvents: "none",
            background: "radial-gradient(45% 40% at 50% 35%, rgba(139,92,246,.14), transparent 70%)",
          }}
        />
        <HeroIntro />

        <motion.div
          initial={{ opacity: 0, y: -8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 0.05 }}
          style={{ marginBottom: 22 }}
        >
          <LanguageBar />
        </motion.div>

        <h1 style={{ fontSize: "clamp(38px, 5.5vw, 68px)", lineHeight: 0.98, letterSpacing: "-0.05em", fontWeight: 800, margin: 0 }}>
          {t.hero.words.map((w, i) => (
            <motion.span
              key={`${w}-${i}`}
              initial={{ opacity: 0, y: 32 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.7, delay: 0.08 + i * 0.07, ease: [0.22, 1, 0.36, 1] }}
              style={{ display: "inline-block", marginRight: "0.22em" }}
            >
              {w}
            </motion.span>
          ))}
          <br />
          <motion.span
            initial={{ opacity: 0, scale: 0.9, rotate: -4 }}
            animate={{ opacity: 1, scale: 1, rotate: -2 }}
            transition={{ duration: 1, delay: 0.5, type: "spring", stiffness: 120, damping: 12 }}
            className="hand grad-text"
            style={{ display: "inline-block", fontSize: "1.18em", fontWeight: 700, letterSpacing: "-0.01em", padding: "0 .1em" }}
          >
            {t.hero.highlight}
          </motion.span>
        </h1>

        <motion.p
          className="lead"
          initial={{ opacity: 0, y: 16 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.8, delay: 0.7 }}
          style={{ margin: "22px auto 0", maxWidth: 560 }}
        >
          {t.hero.leadPrefix}<b style={{ color: "var(--text)" }}>{t.hero.leadBold}</b>{t.hero.leadSuffix}
        </motion.p>

        <motion.div
          initial={{ opacity: 0, y: 16 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.8, delay: 0.85 }}
          style={{ display: "flex", gap: 12, justifyContent: "center", flexWrap: "wrap", marginTop: 30, pointerEvents: "auto" }}
        >
          <a className="btn btn-primary" href={best.href}>
            <Download size={18} /> {t.hero.downloadFor} {os === "windows" ? "Windows" : os === "linux" ? "Linux" : os === "android" || os === "phone" ? "Android" : "Mac"}
          </a>
          <a className="btn btn-ghost" href={REPO} target="_blank" rel="noreferrer">
            <GithubIcon size={18} /> {t.hero.starGithub}
          </a>
          <a href={PRODUCT_HUNT.badgeHref} target="_blank" rel="noopener" style={{ display: "inline-flex", alignItems: "center" }} aria-label="dot! on Product Hunt">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={PRODUCT_HUNT.badgeImg} alt="dot! on Product Hunt" style={{ height: 44, width: "auto" }} />
          </a>
        </motion.div>

        <motion.p
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 1.2 }}
          style={{ marginTop: 18, color: "var(--muted)", fontSize: 14 }}
        >
          {t.hero.liveHint}
        </motion.p>
      </div>
      <style>{`
        @media (max-width: 700px) { .hero-intro { display: none; } }
        .hero-cursor { opacity: 0; animation-name: heroCursorLife; animation-timing-function: linear; animation-fill-mode: forwards; }
        @keyframes heroCursorLife { 0% { opacity: 0; } 10% { opacity: 1; } 85% { opacity: 1; } 100% { opacity: 0; } }
      `}</style>
    </header>
  );
}
