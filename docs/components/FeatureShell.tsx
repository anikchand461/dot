"use client";

import { motion } from "motion/react";
import { createContext, useContext } from "react";
import { useLang } from "@/lib/i18n";
import { useGlow } from "./ui";

export type FeatureCategory = "all" | "ink" | "diagrams" | "media" | "pages" | "workspace";

export const InstantRevealContext = createContext(false);

export function Card({
  children,
  span = 1,
  style,
}: {
  children: React.ReactNode;
  span?: number;
  style?: React.CSSProperties;
}) {
  const ref = useGlow<HTMLDivElement>();
  const instant = useContext(InstantRevealContext);

  return (
    <motion.div
      ref={ref}
      className="card glow feature"
      initial={{ opacity: 0, y: instant ? 14 : 24 }}
      {...(instant
        ? { animate: { opacity: 1, y: 0 } }
        : {
            whileInView: { opacity: 1, y: 0 },
            viewport: { once: true, amount: "some" },
          })}
      transition={{ duration: instant ? 0.35 : 0.6, ease: [0.22, 1, 0.36, 1] }}
      style={{
        gridColumn: `span ${span}`,
        padding: 26,
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
        ...style,
      }}
    >
      {children}
    </motion.div>
  );
}

export function CardHead({
  kicker,
  title,
  body,
}: {
  kicker: string;
  title: string;
  body: string;
}) {
  const { tr } = useLang();
  return (
    <div style={{ position: "relative", zIndex: 1 }}>
      <div
        style={{
          fontSize: 12,
          fontWeight: 700,
          letterSpacing: ".08em",
          color: "var(--violet-2)",
          textTransform: "uppercase",
        }}
      >
        {tr(kicker)}
      </div>
      <h3 style={{ fontSize: 22, letterSpacing: "-0.02em", margin: "8px 0 8px", lineHeight: 1.15 }}>
        {tr(title)}
      </h3>
      <p style={{ color: "var(--muted)", margin: 0, fontSize: 14.5, lineHeight: 1.5 }}>{tr(body)}</p>
    </div>
  );
}
