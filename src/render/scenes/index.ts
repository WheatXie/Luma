/** Scene registry and SceneAdapter contract */

import type { SceneContext, SceneId } from "../../types.ts";
import type { HybridSurface } from "../surface.ts";
import { ForestCampfireScene } from "./forestCampfire.ts";
import { PlanetScene } from "./planet.ts";
import { RainyNightScene } from "./rainyNight.ts";
import { SakuraLakeScene } from "./sakuraLake.ts";
import { SilverTideScene } from "./silverTide.ts";

export interface SceneAdapter {
  update(ctx: SceneContext): void;
  render(surface: HybridSurface, ctx: SceneContext): void;
  onBurst?(cols: number, rows: number): void;
}

export function createSceneMap(): Record<SceneId, SceneAdapter> {
  return {
    planet: new PlanetScene(),
    sakura_lake: new SakuraLakeScene(),
    forest_campfire: new ForestCampfireScene(),
    silver_tide: new SilverTideScene(),
    rainy_night: new RainyNightScene(),
  };
}
