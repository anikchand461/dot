"use client";

import { useState } from "react";
import { useLang } from "@/lib/i18n";
import { InstantRevealContext, type FeatureCategory } from "./FeatureShell";
import {
  DiagramCard,
  HighlighterFillEraserCard,
  PensCard,
  PressureFeelCard,
  QuickToolsCard,
  SelectionCard,
  ShapeSnapCard,
  ZoomWindowCard,
} from "./FeaturesInkTools";
import {
  CalculatorCard,
  ExportCard,
  LinksStickersCard,
  PageGridCard,
  PdfCard,
  PicturesCropCard,
  SplitViewCard,
  TemplatesCard,
} from "./FeaturesMediaPages";
import {
  AutoUpdateCard,
  BackupDataCard,
  FilesCard,
  FontsCard,
  GuidedTourCard,
  HomeLibraryCard,
  ShortcutsCard,
  ThemesCard,
} from "./FeaturesWorkspace";
import { Reveal } from "./ui";

type FeatureEntry = {
  id: string;
  cat: Exclude<FeatureCategory, "all">;
  render: () => React.ReactNode;
};

const FEATURES: FeatureEntry[] = [
  // Row 1: 2 + 1 = 3
  { id: "pens", cat: "ink", render: () => <PensCard key="pens" /> },
  { id: "pressure", cat: "ink", render: () => <PressureFeelCard key="pressure" /> },
  // Row 2: 1 + 1 + 1 = 3
  { id: "hl-fill-er", cat: "ink", render: () => <HighlighterFillEraserCard key="hl-fill-er" /> },
  { id: "shapes", cat: "diagrams", render: () => <ShapeSnapCard key="shapes" /> },
  { id: "diagrams", cat: "diagrams", render: () => <DiagramCard key="diagrams" /> },
  // Row 3: 1 + 2 = 3
  { id: "selection", cat: "ink", render: () => <SelectionCard key="selection" /> },
  { id: "zoom", cat: "ink", render: () => <ZoomWindowCard key="zoom" /> },
  // Row 4: 1 + 2 = 3
  { id: "quicktools", cat: "ink", render: () => <QuickToolsCard key="quicktools" /> },
  { id: "calc", cat: "diagrams", render: () => <CalculatorCard key="calc" /> },
  // Row 5: 1 + 2 = 3
  { id: "pdf", cat: "media", render: () => <PdfCard key="pdf" /> },
  { id: "split", cat: "pages", render: () => <SplitViewCard key="split" /> },
  // Row 6: 1 + 1 + 1 = 3
  { id: "templates", cat: "pages", render: () => <TemplatesCard key="templates" /> },
  { id: "crop", cat: "media", render: () => <PicturesCropCard key="crop" /> },
  { id: "pagegrid", cat: "pages", render: () => <PageGridCard key="pagegrid" /> },
  // Row 7: 1 + 2 = 3
  { id: "links", cat: "media", render: () => <LinksStickersCard key="links" /> },
  { id: "export", cat: "pages", render: () => <ExportCard key="export" /> },
  // Row 8: 2 + 1 = 3
  { id: "home", cat: "workspace", render: () => <HomeLibraryCard key="home" /> },
  { id: "fonts", cat: "media", render: () => <FontsCard key="fonts" /> },
  // Row 9: 1 + 1 + 1 = 3
  { id: "themes", cat: "workspace", render: () => <ThemesCard key="themes" /> },
  { id: "shortcuts", cat: "workspace", render: () => <ShortcutsCard key="shortcuts" /> },
  { id: "files", cat: "workspace", render: () => <FilesCard key="files" /> },
  // Row 10: 1 + 1 + 1 = 3
  { id: "backup", cat: "workspace", render: () => <BackupDataCard key="backup" /> },
  { id: "update", cat: "workspace", render: () => <AutoUpdateCard key="update" /> },
  { id: "tour", cat: "workspace", render: () => <GuidedTourCard key="tour" /> },
];

const TABS: { id: FeatureCategory; label: string }[] = [
  { id: "all", label: `All features (${FEATURES.length})` },
  { id: "ink", label: "Ink & tools" },
  { id: "diagrams", label: "Diagrams & math" },
  { id: "media", label: "PDF, media & fonts" },
  { id: "pages", label: "Pages & export" },
  { id: "workspace", label: "Library & workspace" },
];

export default function Features() {
  const { t, tr } = useLang();
  const [cat, setCat] = useState<FeatureCategory>("all");
  const [hasFiltered, setHasFiltered] = useState(false);
  const shown = cat === "all" ? FEATURES : FEATURES.filter((f) => f.cat === cat);

  const selectCat = (next: FeatureCategory) => {
    setHasFiltered(true);
    setCat(next);
  };

  return (
    <section id="features" className="section">
      <div className="wrap">
        <Reveal>
          <span className="eyebrow">{t.features.eyebrow}</span>
          <h2 className="h2">{t.features.title}</h2>
          <p className="lead">{t.features.subtitle}</p>
        </Reveal>

        <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginTop: 28 }}>
          {TABS.map((t) => {
            const on = cat === t.id;
            return (
              <button
                key={t.id}
                onClick={() => selectCat(t.id)}
                style={{
                  padding: "8px 15px",
                  borderRadius: 999,
                  fontSize: 13.5,
                  fontWeight: 600,
                  background: on ? "var(--violet)" : "#1b1c22",
                  color: on ? "#fff" : "var(--muted)",
                  border: on ? "1px solid rgba(255,255,255,.18)" : "1px solid var(--line)",
                  transition: "background .2s, color .2s",
                }}
              >
                {tr(t.label)}
              </button>
            );
          })}
        </div>

        <InstantRevealContext.Provider value={hasFiltered}>
          <div key={cat} className="bento" style={{ marginTop: 30 }}>
            {shown.map((f) => f.render())}
          </div>
        </InstantRevealContext.Provider>
      </div>
      <style>{`
        .bento { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); grid-auto-flow: dense; gap: 18px; }
        @media (max-width: 1000px) { .bento { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
        @media (max-width: 780px) { .stack-sm { grid-template-columns: minmax(0,1fr) !important; } }
        @media (max-width: 680px) { .bento { grid-template-columns: minmax(0, 1fr); } .bento .feature { grid-column: span 1 !important; } }
      `}</style>
    </section>
  );
}
