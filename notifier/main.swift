import Foundation
import UserNotifications

func fail(_ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(1)
}

let args = CommandLine.arguments
guard args.count == 4 else { exit(0) }
let center = UNUserNotificationCenter.current()
center.requestAuthorization(options: [.alert, .sound]) { allowed, error in
    if let error = error { fail(error.localizedDescription + " Check System Settings → Notifications → PR Watch.") }
    guard allowed else { fail("Allow PR Watch in System Settings → Notifications.") }
    let content = UNMutableNotificationContent()
    content.title = args[1]
    content.subtitle = args[2]
    content.body = args[3]
    content.sound = .default
    center.add(UNNotificationRequest(identifier: UUID().uuidString, content: content, trigger: nil)) { error in
        if let error = error { fail(error.localizedDescription + " Check System Settings → Notifications → PR Watch.") }
        exit(0)
    }
}
dispatchMain()
