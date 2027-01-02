import Nav from "@/components/Nav";
import Hero from "@/components/Hero";
import UseCases from "@/components/UseCases";
import Features from "@/components/Features";
import WhatsNew from "@/components/WhatsNew";
import Analytics from "@/components/Analytics";
import Leaderboard from "@/components/Leaderboard";
import Performance from "@/components/Performance";
import Compare from "@/components/Compare";
import Download from "@/components/Download";
import Footer from "@/components/Footer";
import { SmoothScroll } from "@/components/ui";
import { LanguageProvider } from "@/lib/i18n";

export default function Page() {
  return (
    <LanguageProvider>
      <SmoothScroll />
      <Nav />
      <main>
        <Hero />
        <UseCases />
        <Features />
        <WhatsNew />
        <Analytics />
        <Leaderboard />
        <Performance />
        <Compare />
        <Download />
      </main>
      <Footer />
    </LanguageProvider>
  );
}
