-- Rex configuration
-- Reload after changes: rex config reload
-- Validate: rex config check

-- Keybindings ---------------------------------------------------------------

-- Pane operations
rex.bind("cmd+d", "pane.split", { direction = "right" })
rex.bind("cmd+shift+d", "pane.split", { direction = "down" })
rex.bind("cmd+shift+x", "pane.close")
rex.bind("cmd+shift+h", "pane.resize", { direction = "left", amount = 10 })
rex.bind("cmd+shift+l", "pane.resize", { direction = "right", amount = 10 })
rex.bind("cmd+shift+k", "pane.resize", { direction = "up", amount = 10 })
rex.bind("cmd+shift+j", "pane.resize", { direction = "down", amount = 10 })

-- Window / tab operations
rex.bind("cmd+t", "client.tab.new")
rex.bind("cmd+w", "client.tab.close")
-- rex.bind("cmd+shift+left", "client.tab.prev")
-- rex.bind("cmd+shift+right", "client.tab.next")
rex.bind("cmd+shift+1", "client.tab.goto", { index = 1 })
rex.bind("cmd+shift+2", "client.tab.goto", { index = 2 })
rex.bind("cmd+shift+3", "client.tab.goto", { index = 3 })
rex.bind("cmd+shift+4", "client.tab.goto", { index = 4 })
rex.bind("cmd+shift+5", "client.tab.goto", { index = 5 })
rex.bind("cmd+shift+6", "client.tab.goto", { index = 6 })
rex.bind("cmd+shift+7", "client.tab.goto", { index = 7 })
rex.bind("cmd+shift+8", "client.tab.goto", { index = 8 })
rex.bind("cmd+shift+9", "client.tab.goto", { index = 9 })

-- Zoom / unzoom
rex.bind("cmd+shift+z", "pane.zoom")

-- Session operations
rex.bind("cmd+shift+s", "session.switch")

-- Terminal
rex.bind("cmd+shift+c", "com.superlogical.terminal.clear")
rex.bind("cmd+shift+r", "com.superlogical.terminal.reset")

-- Split direction key sequence (ctrl+b > like tmux)
rex.mode("split", { exclusive = true })
rex.bind("split/escape", "client.mode.exit")
rex.bind("split/right", "pane.split", { direction = "right" })
rex.bind("split/left", "pane.split", { direction = "left" })
rex.bind("split/down", "pane.split", { direction = "down" })
rex.bind("split/up", "pane.split", { direction = "up" })
rex.bind("ctrl+b>s", "client.mode.enter", { name = "split" })

-- Resize direction key sequence
rex.mode("resize", { exclusive = true })
rex.bind("resize/escape", "client.mode.exit")
rex.bind("resize/left", "pane.resize", { direction = "left", amount = 5 })
rex.bind("resize/right", "pane.resize", { direction = "right", amount = 5 })
rex.bind("resize/up", "pane.resize", { direction = "up", amount = 5 })
rex.bind("resize/down", "pane.resize", { direction = "down", amount = 5 })
rex.bind("ctrl+b>r", "client.mode.enter", { name = "resize" })

-- Settings ------------------------------------------------------------------

-- Don't auto-resume untrusted programs by default
rex.set("resume.trust.codex", false)
