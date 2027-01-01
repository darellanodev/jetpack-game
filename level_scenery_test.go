package main

import "testing"

func TestLevelScenery(t *testing.T) {
	for _, options := range []string{
		"planet fire background1",
		"planet green background2 none\nenemy 0 0",
		"enemy 896 640\r\nplanet ice background1",
		"planet fire background2 none",
	} {
		if !isLevelValid(enemyTestLevel + "\n" + options) {
			t.Errorf("rejected %q", options)
		}
	}
	for _, options := range []string{
		"planet", "planet fire", "planet unknown background1", "planet fire background999",
		"planet green mainmenu", "planet fire blinking_star", "planet fire background1 green",
		"planet fire background1 none extra", "planet fire background1\nplanet ice background2",
		"enemy 0 0\nenemy 1 1", "planet ice background2\nenemy 897 0",
		"planet ice background1\nenemy 2 3\nother", "planet fire background1\nunknown",
	} {
		if isLevelValid(enemyTestLevel + "\n" + options) {
			t.Errorf("accepted %q", options)
		}
	}
}

func TestLegacyAndCustomScenery(t *testing.T) {
	original := levels
	t.Cleanup(func() { levels = original })
	levels = nil
	level := NewLevel()
	for _, tc := range []struct {
		options, planet, background, trees string
	}{
		{"", "fire", "background1", "fire"},
		{"\nenemy 0 0", "fire", "background2", "fire"},
		{"", "fire", "background1", "fire"},
		{"\nplanet ice background2", "ice", "background2", "none"},
		{"\nplanet green background1 fire", "green", "background1", "fire"},
		{"\nplanet fire background2 none", "fire", "background2", "none"},
		{"", "fire", "background1", "fire"},
	} {
		levels = append(levels, enemyTestLevel+tc.options)
		level.Next()
		if level.planet != tc.planet || level.background != tc.background || level.trees != tc.trees {
			t.Errorf("level %d: got %+v", level.number, level.levelOptions)
		}
	}
}

func TestTreesFollowLevelChanges(t *testing.T) {
	g := lifeTestGame(t)
	if len(g.trees) != 5 {
		t.Errorf("expected five fire trees, got %d", len(g.trees))
	}
	levels[1] = "one tree\n000000\n000000\n000000\n000000\n000000\n122222"
	levels = append(levels, enemyTestLevel+"\nplanet green background2\nenemy 0 0")
	g.status = GameStatusInit
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if len(g.trees) != 1 {
		t.Errorf("expected a single tree on the only normal floor, got %d", len(g.trees))
	}
	g.status = GameStatusInit
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if len(g.trees) != 0 || g.level.background != "background2" || g.level.enemyX != 0 || g.level.enemyY != 0 {
		t.Errorf("level override: %d trees, %+v", len(g.trees), g.level.levelOptions)
	}
	g.status = GameStatusResetGame
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if len(g.trees) != 5 {
		t.Error("lost the fire trees after restarting")
	}
}
