/** Scene registry and SceneAdapter contract */

import type { SceneContext, SceneId } from "../../types.ts";
import type { HybridSurface } from "../surface.ts";
import { PlanetScene } from "./planet.ts";
import { SakuraLakeScene } from "./sakuraLake.ts";

export interface SceneAdapter {
  update(ctx: SceneContext): void;
  render(surface: HybridSurface, ctx: SceneContext): void;
  onBurst?(cols: number, rows: number): void;
}

export function createSceneMap(): Record<SceneId, SceneAdapter> {
  return {
    planet: new PlanetScene(),
    sakura_lake: new SakuraLakeScene(),
  };
}
