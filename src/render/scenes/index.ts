/** Scene registry and SceneAdapter contract */

import type { SceneContext, SceneId } from "../../types.ts";
import type { HybridSurface } from "../surface.ts";
import { CyberRainScene } from "./cyberRain.ts";
import { EmberHearthScene } from "./emberHearth.ts";
import { PlanetScene } from "./planet.ts";
import { SonarSeaScene } from "./sonarSea.ts";
import { SpiralNebulaScene } from "./spiralNebula.ts";

export interface SceneAdapter {
  update(ctx: SceneContext): void;
  render(surface: HybridSurface, ctx: SceneContext): void;
  onBurst?(cols: number, rows: number): void;
}

export function createSceneMap(): Record<SceneId, SceneAdapter> {
  return {
    planet: new PlanetScene(),
    sonar_sea: new SonarSeaScene(),
    cyber_rain: new CyberRainScene(),
    spiral_nebula: new SpiralNebulaScene(),
    ember_hearth: new EmberHearthScene(),
  };
}
