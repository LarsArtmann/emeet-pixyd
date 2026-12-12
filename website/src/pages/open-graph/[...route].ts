import { getCollection } from "astro:content";
import { OGImageRoute } from "astro-og-canvas";
import { siteConfig } from "../../data/config";

// One OpenGraph image route for the whole site. Keys are the docs
// content-entry IDs, so a docs page's image is `/open-graph/<id>.png`, which
// the Head override references. The landing page is the extra `home` key.
const collectionEntries = await getCollection("docs");

const pages: Record<string, { title: string; description: string }> = Object.fromEntries([
  ...collectionEntries.map(({ id, data }) => [
    id,
    { title: data.title, description: data.description },
  ]),
  [
    "home",
    {
      title: siteConfig.name,
      description:
        "Auto-activation daemon for the EMEET PIXY webcam on Linux. Face tracking, privacy mode, audio switching.",
    },
  ],
]);

// The canvas clips what does not fit and never reports it, so long titles
// step down in size instead. Widths were checked against rendered images.
function titleSize(title: string): number {
  const longestLine = Math.max(...title.split(" ").reduce<string[]>((lines, word) => {
    const last = lines.at(-1);
    if (last === undefined || last.length + word.length + 1 > 26) lines.push(word);
    else lines[lines.length - 1] = `${last} ${word}`;
    return lines;
  }, []).map((line) => line.length));
  if (longestLine <= 14) return 64;
  if (longestLine <= 20) return 54;
  return 44;
}

export const { getStaticPaths, GET } = await OGImageRoute({
  pages,

  getImageOptions: (_path, page) => ({
    title: page.title,
    description: page.description,
    logo: {
      path: "src/assets/docs-logo.png",
      size: [64, 64],
    },
    bgGradient: [
      [17, 15, 26],
      [38, 26, 66],
    ],
    border: {
      color: [139, 92, 246],
      width: 12,
    },
    // The OG renderer defaults to fetching Noto Sans from the fontsource API at
    // build time; the committed latin-subset TTF keeps the build hermetic.
    fonts: ["src/assets/fonts/noto-sans-latin-400-normal.ttf"],
    font: {
      title: {
        color: [244, 242, 255],
        size: titleSize(page.title),
      },
      description: {
        color: [167, 158, 199],
        size: 34,
      },
    },
    padding: 72,
  }),
});
