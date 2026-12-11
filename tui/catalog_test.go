package tui

// Test-only catalog, panels and kinds. They exercise the shared binding,
// guide and palette code with representative actions while keeping
// application names out of the shared package.

const (
	panelLeft   Panel = "left"
	panelRight  Panel = "right"
	panelThird  Panel = "third"
	panelFourth Panel = "fourth"
	panelFifth  Panel = "fifth"
	panelSixth  Panel = "sixth"
)

const (
	actionViewOne   Action = "view_one"
	actionViewTwo   Action = "view_two"
	actionViewThree Action = "view_three"
	actionViewFour  Action = "view_four"
	actionEdit      Action = "edit"
	actionCheck     Action = "check"
	actionPrune     Action = "prune"
	actionLeaveRun  Action = "leave_run"
	actionTakeover  Action = "toggle_takeover"
	actionNewItem   Action = "new-item"
	actionNewPage   Action = "new-page"
	actionTheme     Action = "theme"
	actionReload    Action = "reload"
	actionClear     Action = "clear"
	actionExport    Action = "export"
	actionFixKeys   Action = "fix-keys"
	actionSettings  Action = "settings"
)

var (
	kindCommands = Kind{Tag: "command", Group: "commands"}
	kindItems    = Kind{Tag: "item", Group: "items", Loading: true}
	kindPlugins  = Kind{Tag: "plugin", Group: "plugins"}
	kindActions  = TUIActionKind
)

func testKinds() []Kind { return []Kind{kindCommands, kindItems, kindActions} }

func testCatalog() Catalog {
	c := CommonCatalog()
	return append(c,
		Definition{actionViewOne, "Show one", GlobalScope(), []string{"1"}, true, false},
		Definition{actionViewTwo, "Show two", GlobalScope(), []string{"2"}, true, false},
		Definition{actionViewThree, "Show three", GlobalScope(), []string{"3"}, true, false},
		Definition{actionViewFour, "Show four", GlobalScope(), []string{"4"}, true, false},
		Definition{actionEdit, "Edit the selection", PanelsScope(panelThird, panelLeft, panelFourth, panelFifth), []string{"e"}, true, false},
		Definition{actionCheck, "Run the checks", PanelsScope(panelLeft), []string{"c"}, true, false},
		Definition{actionPrune, "Prune the evidence", PanelsScope(panelFifth), []string{"P"}, true, false},
		Definition{actionNewItem, "Add an item", PanelsScope(panelLeft), []string{"n"}, true, false},
		Definition{actionNewPage, "Add a page", PanelsScope(panelThird), []string{"n"}, true, false},
		Definition{actionLeaveRun, "Give the keys back", RunScope(), []string{"ctrl-g"}, true, false},
		Definition{actionTakeover, "Switch to takeover", RunScope(), []string{"ctrl-t"}, true, true},
		Definition{actionTheme, "Switch the theme", GlobalScope(), nil, true, false},
		Definition{actionReload, "Read the config again", GlobalScope(), nil, true, false},
		Definition{actionClear, "Empty the history", GlobalScope(), nil, true, false},
		Definition{actionExport, "Save the transcript", GlobalScope(), nil, true, false},
		Definition{actionFixKeys, "Fix key clashes", GlobalScope(), nil, true, false},
		Definition{actionSettings, "Edit settings", GlobalScope(), nil, true, false},
	)
}
