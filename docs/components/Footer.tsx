"use client";

import { PRODUCT_HUNT, REPO, VERSION } from "@/lib/data";
import { LanguageBar, useLang } from "@/lib/i18n";
import { GithubIcon, Logo, Wordmark } from "./ui";

export default function Footer() {
  const { t, tr } = useLang();
  const col = (title: string, links: [string, string][]) => (
    <div>
      <div style={{ color: "var(--text)", fontWeight: 700, marginBottom: 12 }}>{title}</div>
      <div style={{ display: "grid", gap: 8 }}>
        {links.map(([l, h]) => (
          <a key={l} href={h} className="footer-link" style={{ color: "var(--muted)" }}>
            {l}
          </a>
        ))}
      </div>
    </div>
  );

  return (
    <footer className="footer">
      <div
        aria-hidden
        style={{
          position: "absolute",
          left: "50%",
          bottom: "-120px",
          transform: "translateX(-50%)",
          width: "min(960px, 110vw)",
          height: 360,
          background:
            "radial-gradient(50% 60% at 50% 60%, rgba(139, 92, 246, 0.24), rgba(236, 72, 153, 0.12) 45%, transparent 72%)",
          filter: "blur(32px)",
          pointerEvents: "none",
        }}
      />

      <div className="wrap footer-cols" style={{ display: "grid", gridTemplateColumns: "minmax(0,1.4fr) repeat(3, minmax(0,1fr))", gap: 30, position: "relative" }}>
        <div>
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
            <Logo size={28} />
            <Wordmark size={20} />
          </div>
          <p style={{ marginTop: 12, maxWidth: 320 }}>
            {t.footer.tagline}
          </p>
          <p style={{ marginTop: 8, fontSize: 12.5, color: "var(--muted)" }}>
            {t.footer.languagesNote}
          </p>
          <div style={{ marginTop: 10 }}>
            <LanguageBar compact />
          </div>
          <div style={{ display: "flex", gap: 18, flexWrap: "wrap", marginTop: 6 }}>
            <a href={REPO} target="_blank" rel="noopener" className="footer-link" style={{ display: "inline-flex", alignItems: "center", gap: 8 }}>
              <GithubIcon size={16} /> GitHub
            </a>
            <a href={PRODUCT_HUNT.link} target="_blank" rel="noopener" className="footer-link" style={{ display: "inline-flex", alignItems: "center", gap: 8 }}>
              <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden>
                <circle cx="8" cy="8" r="8" fill="#ff6154" />
                <path d="M6.4 4.4h2.3a2 2 0 0 1 0 4H6.4v3.2H5V4.4h1.4Zm0 1.3v1.4h2.3a.7.7 0 0 0 0-1.4H6.4Z" fill="#fff" />
              </svg>
              Product Hunt
            </a>
          </div>
        </div>
        {col(tr("Product"), [
          [t.nav.features, "#features"],
          [t.nav.whatsNew, "#new"],
          [t.nav.analytics, "#analytics"],
          [t.nav.leaderboard, "#leaderboard"],
        ])}
        {col(tr("Compare"), [
          [t.nav.performance, "#performance"],
          [tr("Compare"), "#compare"],
          [t.nav.download, "#download"],
        ])}
        {col(tr("Resources"), [
          ["Releases", `${REPO}/releases`],
          ["Report an issue", `${REPO}/issues`],
          ["Product Hunt", PRODUCT_HUNT.link],
          ["Apache 2.0", `${REPO}/blob/main/LICENSE`],
        ])}
      </div>

      <div
        className="wrap"
        style={{
          marginTop: 40,
          paddingTop: 22,
          borderTop: "1px solid var(--line)",
          display: "flex",
          justifyContent: "space-between",
          flexWrap: "wrap",
          gap: 10,
          fontSize: 13,
          color: "var(--faint)",
          position: "relative",
        }}
      >
        <span>dot! v{VERSION} · Free &amp; open source</span>
        <span>Leaderboard and Analytics on this page show sample data.</span>
      </div>

      {/* Big stylish dot! centerpiece */}
      <div className="wrap" style={{ position: "relative", textAlign: "center", paddingTop: 28, paddingBottom: 14, userSelect: "none" }}>
        <div className="footer-hero-word" aria-hidden>
          <span className="footer-dot">dot</span>
          <span className="footer-bang">!</span>
        </div>
        <svg viewBox="0 0 460 28" style={{ width: "min(360px, 68vw)", height: "auto", display: "block", margin: "-6px auto 0", opacity: 0.72 }} aria-hidden>
          <defs>
            <linearGradient id="footer-ink" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stopColor="#8b5cf6" stopOpacity="0" />
              <stop offset="28%" stopColor="#8b5cf6" />
              <stop offset="72%" stopColor="#ec4899" />
              <stop offset="100%" stopColor="#ec4899" stopOpacity="0" />
            </linearGradient>
          </defs>
          <path d="M 16 18 Q 220 4, 444 15" fill="none" stroke="url(#footer-ink)" strokeWidth="4" strokeLinecap="round" />
        </svg>
      </div>

      <style>{`
        .footer-link { transition: color .18s ease; }
        .footer-link:hover { color: var(--text) !important; }
        .footer-hero-word {
          font-size: clamp(98px, 24vw, 290px);
          font-weight: 800;
          letter-spacing: -0.065em;
          line-height: 0.84;
          display: inline-flex;
          align-items: baseline;
        }
        .footer-dot {
          background: linear-gradient(180deg, #f5f4fb 0%, #b8b5cf 56%, rgba(238, 237, 245, 0.08) 100%);
          -webkit-background-clip: text;
          background-clip: text;
          color: transparent;
        }
        .footer-bang {
          background: linear-gradient(155deg, #c4b5fd 0%, #8b5cf6 46%, #ec4899 100%);
          -webkit-background-clip: text;
          background-clip: text;
          color: transparent;
          filter: drop-shadow(0 14px 36px rgba(139, 92, 246, 0.45));
        }
        @media (max-width: 760px) {
          .footer-cols { grid-template-columns: repeat(2, minmax(0, 1fr)) !important; }
        }
        @media (max-width: 480px) {
          .footer-cols { grid-template-columns: minmax(0, 1fr) !important; gap: 22px !important; }
        }
      `}</style>
    </footer>
  );
}
