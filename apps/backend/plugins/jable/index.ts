import { runPlugin } from "@playingwithclouds/veil-sdk";
import packageJson from "./package.json" with { type: "json" };
import { scrape } from "./src/scrape.ts";
import { sceneList } from "./src/scenes.ts";
import { resolve } from "./src/resolve.ts";

runPlugin({
  meta: {
    name: "jable",
    display_name: "Jable",
    description: "Adult JAV streaming site: browse, search and scrape videos from jable.tv",
    icon: "https://assets-cdn.jable.tv/assets/icon/favicon.png",
    version: packageJson.version,
    capabilities: ["scene:find", "scene:list", "scene:list:page", "stream:resolve"],
    domains: ["jable.tv"],
    content: ["jav"],
    requires_solver: true,
  },
  find: (url) => scrape(url),
  sceneList,
  resolve: (url) => resolve(url),
});
