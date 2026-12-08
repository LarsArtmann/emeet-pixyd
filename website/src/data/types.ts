export const featureIconKeys = [
  "eye",
  "shield",
  "volume",
  "globe",
  "bolt",
  "chart",
  "plug",
  "terminal",
] as const;
export type FeatureIcon = (typeof featureIconKeys)[number];

export interface Feature {
  icon: FeatureIcon;
  title: string;
  desc: string;
}

export const useCaseIconKeys = ["video", "chat", "stream", "mic", "shield", "camera"] as const;
export type UseCaseIcon = (typeof useCaseIconKeys)[number];

export const uiIconKeys = [
  "arrow-external",
  "arrow-right",
  "download",
  "github",
  "menu",
  "close",
  "sun",
  "moon",
  "star",
] as const;
export type UIIcon = (typeof uiIconKeys)[number];

export type IconName = FeatureIcon | UseCaseIcon | UIIcon;
