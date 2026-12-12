// Package scenes implements Luma's ambient background scenes and scene registry.
package scenes

import "github.com/WheatXie/Luma/internal/art"

// SceneAdapter is the contract implemented by every ambient background scene.
type SceneAdapter interface {
	Update(ctx art.SceneContext)
	Render(surface *art.HybridSurface, ctx art.SceneContext)
	OnBurst(cols, rows int)
}

// CreateSceneMap constructs all ambient scenes keyed by SceneID.
func CreateSceneMap() map[string]SceneAdapter {
	return map[string]SceneAdapter{
		"planet":          NewPlanetScene(),
		"sakura_lake":     NewSakuraLakeScene(),
		"forest_campfire": NewForestCampfireScene(),
		"silver_tide":     NewSilverTideScene(),
		"rainy_night":     NewRainyNightScene(),
	}
}
