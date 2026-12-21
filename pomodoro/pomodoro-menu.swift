// Menu bar item for pomodoro. Shows the ripening tomato and time left; the menu
// has status, today's breaks and Start/Stop/Restart/Skip. All state comes from
// `pomodoro info`, all actions run `pomodoro <command>`.
// Built and loaded by install-menu.sh.
import AppKit

let home = NSHomeDirectory()
let script = home + "/dotfiles/pomodoro/pomodoro"
let iconDir = home + "/dotfiles/pomodoro/icons"

func run(_ args: [String]) -> String {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: "/bin/bash")
    p.arguments = [script] + args
    let out = Pipe()
    p.standardOutput = out
    p.standardError = FileHandle.nullDevice
    do { try p.run() } catch { return "" }
    let data = out.fileHandleForReading.readDataToEndOfFile()
    p.waitUntilExit()
    return String(decoding: data, as: UTF8.self)
}

struct Info {
    var running = false
    var phase = ""
    var left = 0
    var done = 0
    var total = 1
    var stage = 0

    init() {
        var kv = [String: String]()
        for line in run(["info"]).split(separator: "\n") {
            let parts = line.split(separator: "=", maxSplits: 1).map(String.init)
            if parts.count == 2 { kv[parts[0]] = parts[1] }
        }
        running = kv["running"] == "1"
        phase = kv["phase"] ?? ""
        left = Int(kv["left"] ?? "") ?? 0
        done = Int(kv["done"] ?? "") ?? 0
        total = Int(kv["total"] ?? "") ?? 1
        stage = Int(kv["stage"] ?? "") ?? 0
    }

    var title: String {
        guard running else { return "off" }
        switch phase {
        case "focus": return "\(left / 60)m"
        case "break": return "break \(left / 60)m"
        case "snoozed": return "snoozed"
        case "checkin": return "check in"
        default: return "…"
        }
    }

    var statusLine: String {
        guard running else { return "Stopped" }
        let mins = left / 60, secs = left % 60
        let name = phase.prefix(1).uppercased() + phase.dropFirst()
        return phase == "checkin" || phase.isEmpty
            ? "Waiting for check-in" : String(format: "%@: %dm%02ds left", name, mins, secs)
    }
}

final class App: NSObject, NSApplicationDelegate, NSMenuDelegate {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    let menu = NSMenu()

    func applicationDidFinishLaunching(_ n: Notification) {
        NSApp.setActivationPolicy(.accessory)
        menu.delegate = self
        item.menu = menu
        refresh()
        Timer.scheduledTimer(withTimeInterval: 5, repeats: true) { [weak self] _ in
            self?.refresh()
        }
    }

    func menuWillOpen(_ m: NSMenu) { refresh() }

    func refresh() {
        let info = Info()
        if let b = item.button {
            let img = NSImage(contentsOfFile: "\(iconDir)/tomato-\(info.stage).icns")
            img?.size = NSSize(width: 18, height: 18)
            b.image = img
            b.imagePosition = .imageLeft
            b.title = " " + info.title
        }
        menu.removeAllItems()
        for text in [info.statusLine, "Breaks today: \(info.done) of \(info.total)"] {
            let it = NSMenuItem(title: text, action: nil, keyEquivalent: "")
            it.isEnabled = false
            menu.addItem(it)
        }
        menu.addItem(.separator())
        let actions: [(String, String)] = info.running
            ? [("Skip break", "skip"), ("Restart (resets timer)", "restart"), ("Stop", "stop")]
            : [("Start", "start")]
        for (label, cmd) in actions {
            let it = NSMenuItem(title: label, action: #selector(act(_:)), keyEquivalent: "")
            it.target = self
            it.representedObject = cmd
            menu.addItem(it)
        }
        menu.addItem(.separator())
        menu.addItem(NSMenuItem(title: "Quit menu", action: #selector(NSApplication.terminate(_:)),
                                keyEquivalent: ""))
    }

    @objc func act(_ sender: NSMenuItem) {
        guard let cmd = sender.representedObject as? String else { return }
        DispatchQueue.global().async {
            _ = run([cmd])
            DispatchQueue.main.async { self.refresh() }
        }
    }
}

let app = NSApplication.shared
let delegate = App()
app.delegate = delegate
app.run()
