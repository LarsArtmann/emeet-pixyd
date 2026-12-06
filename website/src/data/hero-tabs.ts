export type HeroTokenKind = "muted" | "accent" | "amber" | "inline" | "plain";

export type HeroToken = { text: string; kind: HeroTokenKind };

export type HeroLine = HeroToken[];

export type HeroTabId = "nix" | "tarball" | "control";

export interface HeroTab {
  id: HeroTabId;
  label: string;
  lines: HeroLine[];
}

const t = (text: string, kind: HeroTokenKind = "plain"): HeroToken => ({ text, kind });

const nixLines: HeroLine[] = [
  [t("# flake.nix", "muted")],
  [t(`inputs.emeet-pixyd.url = "github:LarsArtmann/emeet-pixyd";`)],
  [],
  [t("# your NixOS configuration", "muted")],
  [t("hardware.emeet-pixy = {")],
  [t("  enable = true;")],
  [t(`  user = "your-username";`)],
  [t("};")],
];

const tarballLines: HeroLine[] = [
  [t("# Download and verify", "muted")],
  [
    t(
      "curl -LO https://github.com/LarsArtmann/emeet-pixyd/releases/latest/download/emeet-pixyd_linux_amd64.tar.gz",
    ),
  ],
  [
    t(
      "curl -LO https://github.com/LarsArtmann/emeet-pixyd/releases/latest/download/checksums.txt",
    ),
  ],
  [t("sha256sum -c checksums.txt --ignore-missing")],
  [],
  [t("# Install, then add the udev rule and the service (see the install guide)", "muted")],
  [t("install -Dm 755 emeet-pixyd ~/.local/bin/emeet-pixyd")],
  [],
  [t("emeet-pixyd", "accent"), t(" "), t("status", "amber")],
];

const controlLines: HeroLine[] = [
  [t("emeet-pixyd", "accent"), t(" "), t("track", "amber"), t("        "), t("# face tracking on", "inline")],
  [t("emeet-pixyd", "accent"), t(" "), t("privacy", "amber"), t("      "), t("# lens covered", "inline")],
  [t("emeet-pixyd", "accent"), t(" "), t("center", "amber"), t("       "), t("# back to the middle", "inline")],
  [t("emeet-pixyd", "accent"), t(" "), t("pan", "amber"), t(" rel-20   "), t("# relative move", "inline")],
  [t("emeet-pixyd", "accent"), t(" "), t("battery", "amber"), t("      "), t("# charge level, when the camera answers", "inline")],
];

export const heroTabs: HeroTab[] = [
  { id: "nix", label: "NixOS", lines: nixLines },
  { id: "tarball", label: "Tarball", lines: tarballLines },
  { id: "control", label: "Control", lines: controlLines },
];

const kindClass: Record<HeroTokenKind, string> = {
  muted: "text-text-muted",
  accent: "text-accent",
  amber: "text-amber",
  inline: "text-code-comment",
  plain: "",
};

export function escapeHtml(text: string): string {
  return text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

export function tokenClass(kind: HeroTokenKind): string {
  return kindClass[kind];
}

export function renderLineHtml(line: HeroLine): string {
  return line
    .map((token) => {
      const cls = tokenClass(token.kind);

      return cls ? `<span class="${cls}">${escapeHtml(token.text)}</span>` : escapeHtml(token.text);
    })
    .join("");
}

export function renderPlainText(lines: HeroLine[]): string {
  return lines.map((line) => line.map((token) => token.text).join("")).join("\n");
}
