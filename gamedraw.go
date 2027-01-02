package main

import (
	"image"
	"image/color"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/darellanodev/jetpack-game/objects"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

const (
	mainMenuEdgeMargin = 24
	repoURL            = "https://github.com/darellanodev/jetpack-game"
)

func mainMenuRepoLinkBounds() image.Rectangle {
	bounds := text.BoundString(lib.MplusSmallFont, repoURL)
	x := mainMenuEdgeMargin
	y := appHeight - mainMenuEdgeMargin
	return image.Rect(
		x+bounds.Min.X,
		y+bounds.Min.Y,
		x+bounds.Max.X,
		y+bounds.Max.Y,
	)
}

func (g *Game) getWidthText(textLine string) int {
	width := 0

	if len(textLine) < 10 {
		width = appWidth/2 - 100
	}
	if len(textLine) > 10 && len(textLine) < 17 {
		width = appWidth / 3
	}
	if len(textLine) > 17 && len(textLine) < 30 {
		width = appWidth / 4
	}
	if len(textLine) > 30 && len(textLine) < 40 {
		width = appWidth / 8
	}
	return width
}

func (g *Game) drawVerticalTexts(screen *ebiten.Image, textLines []string) {
	posY := 100
	heigth := appHeight/2 - 150
	for _, textLine := range textLines {
		text.Draw(screen, textLine, lib.MplusNormalFont, g.getWidthText(textLine), heigth+posY, color.White)
		posY += 50
	}
}

func (g *Game) Draw(screen *ebiten.Image) {

	if g.status == GameStatusMainMenu {
		g.mainmenu.Draw(screen)
		versionLabel := "v" + appVersion
		bounds := text.BoundString(lib.MplusSmallFont, versionLabel)
		x := appWidth - bounds.Dx() - mainMenuEdgeMargin
		y := appHeight - mainMenuEdgeMargin
		text.Draw(screen, versionLabel, lib.MplusSmallFont, x, y, color.White)
		var repoColor color.Color = color.White
		if g.repoLinkHovered {
			repoColor = color.RGBA{R: 255, G: 255, B: 0, A: 255}
		}
		text.Draw(screen, repoURL, lib.MplusSmallFont, mainMenuEdgeMargin, y, repoColor)
	} else if g.status == GameStatusTravelingToPlanet {
		canSkip := !g.blackfader.IsActive()
		g.planets.Draw(screen, canSkip)
	} else {

		lib.DrawNormalImage(screen, sprites[g.level.background], 0, 0)

		// trees
		for _, tree := range g.trees {
			tree.Draw(screen)
		}

		for _, blinkingStar := range g.blinkingStars {
			blinkingStar.Draw(screen, g.count)
		}

		if g.status == GameStatusPlaying || g.status == GameStatusPaused {
			g.player.Draw(screen, g.count)
		}

		if g.status != GameStatusTravelingToLevel && g.status != GameStatusFinishingLevel {
			g.enemy.Draw(screen)
			g.fuel.Draw(screen)
		}

		if g.showSmokeTime < maxTimeToShowSmoke {
			g.smoke.Draw(screen)
		}

		if g.explosion.Creating && g.showExplosionTime < 50 {
			g.explosion.Draw(screen)
		}

		g.rocket.Draw(screen)

		for _, platform := range g.platforms {
			platform.Draw(screen)
		}
		for i := range g.lavaPlatforms {
			g.lavaPlatforms[i].draw(screen, g.count)
		}

		//draw first lava floors (because then normal floors will be in front of lava floors and it will look better)
		for _, floor := range g.floors {
			if floor.IsLavaFloor() {
				floor.Draw(screen, g.count)
			}
		}
		//then draw normal floors
		for _, floor := range g.floors {
			if floor.FloorType == objects.FloorNormal {
				floor.Draw(screen, g.count)
			}
		}

		if g.status == GameStatusPlaying || g.status == GameStatusPaused {
			g.life.draw(screen, g.count)
		}

		if g.status != GameStatusInit {
			g.hud.Draw(screen)
		}

		if g.status == GameStatusGameComplete {

			displayText := []string{
				"Game Complete!",
				"Thanks for playing, this game is",
				"in an early stage of development",
				"More stuff coming soon.",
				"Press ENTER to play again.",
			}

			g.drawVerticalTexts(screen, displayText)

		}
		if g.status == GameStatusGameOver {

			displayText := []string{
				"Game Over",
				"Press ENTER to play again.",
			}

			g.drawVerticalTexts(screen, displayText)
		}

		if g.status == GameStatusPaused {

			displayText := []string{
				"Paused",
				"Press P to continue",
			}

			g.drawVerticalTexts(screen, displayText)

		}

		if g.soundTextTime > 0 && g.status == GameStatusPlaying {
			soundSwichText := "SOUND OFF"

			if soundEnabled {
				soundSwichText = "SOUND ON"
			}

			displayText := []string{
				soundSwichText,
				"Press S to ON / OFF",
			}

			g.drawVerticalTexts(screen, displayText)
		}

		if g.status == GameStatusTravelingToLevel {

			displayText := []string{
				"Traveling to the",
				"next level...",
			}

			g.drawVerticalTexts(screen, displayText)
		}

	}

	if g.blackfader.IsActive() {
		g.blackfader.Draw(screen)
	}
	// msg := fmt.Sprintf("posX:%d posY:%d, fuelX:%d fuelY:%d, enemyX:%d enemyY:%d", g.player.x, g.player.y, g.fuel.x, g.fuel.y, g.enemy.x, g.enemy.y)
	// msg := fmt.Sprintf("debugMsg:%s soundEnabled: %v lives: %v",g.debugMsg, soundEnabled, g.player.lives)
	// ebitenutil.DebugPrint(screen, msg)

}
