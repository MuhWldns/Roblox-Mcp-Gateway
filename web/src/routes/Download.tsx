import CompanionLayout from "../components/CompanionLayout";
import Metadata from "../components/Metadata";
import DownloadHero from "./DownloadHero";

export default function Download() {
  return (
    <CompanionLayout>
      <Metadata
        title="Download Buildly Companion — Buildly by RBX Royale"
        description="Download Buildly Companion for Windows. Follow the setup guide to connect your computer, Studio project, and AI assistant."
      />
      <DownloadHero />
    </CompanionLayout>
  );
}
