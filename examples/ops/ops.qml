// Ops console — an enterprise-shaped application, not a widget gallery.
//
// The scene is a responsive SPLIT workspace: a service tree on the left, the runs table in
// the middle, a run inspector on the right, a log strip along the bottom and a status bar
// under it. Everything is wired from Go by id (see main.go).
Window {
  id: root
  width: 1280
  height: 800
  color: "#F3F4F6"

  Rectangle {
    id: page
    anchors.fill: parent
    color: "#F3F4F6"

    // ── Menubar ─────────────────────────────────────────────────────
    Rectangle {
      anchors.left: parent.left
      anchors.right: parent.right
      y: 0
      height: 30
      color: "#FFFFFF"
    }

    MenuBar {
      id: menuBar
      x: 8
      y: 1
      width: 640
      height: 28
    }

    // ── Header: the app's name and its two actions ───────────────────
    Rectangle {
      anchors.left: parent.left
      anchors.right: parent.right
      y: 30
      height: 56
      color: "#FFFFFF"
    }

    Rectangle {
      anchors.left: parent.left
      anchors.right: parent.right
      y: 85
      height: 1
      color: "#E5E7EB"
    }

    Text {
      id: appTitle
      x: 20
      y: 40
      width: 180
      height: 30
      text: "Ops console"
      font.pixelSize: 18
      font.weight: 700
      color: "#111827"
    }

    Text {
      id: appSubtitle
      x: 200
      y: 49
      width: 500
      height: 20
      text: "production · eu-west-1"
      font.pixelSize: 12
      font.weight: 400
      color: "#6B7280"
    }

    Button {
      id: refreshButton
      anchors.right: parent.right
      anchors.rightMargin: 140
      y: 40
      width: 100
      height: 36
      text: "Refresh"
    }

    Button {
      id: newRunButton
      anchors.right: parent.right
      anchors.rightMargin: 24
      y: 40
      width: 104
      height: 36
      text: "New run"
    }

    // ── Sidebar: environments and their services ─────────────────────
    Rectangle {
      id: sidebar
      anchors.left: parent.left
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.topMargin: 86
      anchors.bottomMargin: 100
      width: 250
      color: "#FFFFFF"

      Text {
        x: 16
        y: 14
        width: 200
        height: 16
        text: "ENVIRONMENTS"
        font.pixelSize: 11
        font.weight: 700
        color: "#9CA3AF"
      }

      Tree {
        id: serviceTree
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.topMargin: 36
        itemHeight: 26
      }
    }

    // ── The runs table ───────────────────────────────────────────────
    Rectangle {
      id: runsCard
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.leftMargin: 250
      anchors.rightMargin: 290
      anchors.topMargin: 86
      anchors.bottomMargin: 100
      color: "#FFFFFF"
      border.width: 1
      border.color: "#E5E7EB"

      Text {
        id: tableTitle
        x: 18
        y: 12
        width: 400
        height: 24
        text: "Runs"
        font.pixelSize: 14
        font.weight: 700
        color: "#111827"
      }

      Text {
        id: tableCount
        anchors.right: parent.right
        anchors.rightMargin: 18
        y: 16
        width: 270
        height: 18
        text: ""
        font.pixelSize: 12
        font.weight: 400
        color: "#6B7280"
        horizontalAlignment: "right"
      }

      DataTable {
        id: runsTable
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.leftMargin: 18
        anchors.rightMargin: 18
        anchors.topMargin: 46
        anchors.bottomMargin: 16
        alternatingRows: true
        showHeader: true
        showGrid: false
      }
    }

    // ── Inspector ────────────────────────────────────────────────────
    Rectangle {
      id: inspector
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.topMargin: 86
      anchors.bottomMargin: 100
      width: 290
      color: "#FFFFFF"

      Text {
        x: 18
        y: 14
        width: 240
        height: 20
        text: "SELECTED RUN"
        font.pixelSize: 11
        font.weight: 700
        color: "#9CA3AF"
      }

      Text {
        x: 18
        y: 36
        width: 254
        height: 18
        text: "Click a row to inspect it."
        font.pixelSize: 11
        font.weight: 400
        color: "#9CA3AF"
      }

      Text { x: 18; y: 66; width: 70; height: 14; text: "Service"; font.pixelSize: 11; color: "#9CA3AF" }
      Text { id: inspService; x: 18; y: 82; width: 254; height: 20; text: "—"; font.pixelSize: 13; font.weight: 600; color: "#111827" }

      Text { x: 18; y: 118; width: 70; height: 14; text: "Status"; font.pixelSize: 11; color: "#9CA3AF" }
      Text { id: inspStatus; x: 18; y: 134; width: 254; height: 20; text: "—"; font.pixelSize: 13; font.weight: 600; color: "#111827" }

      Text { x: 18; y: 170; width: 70; height: 14; text: "Duration"; font.pixelSize: 11; color: "#9CA3AF" }
      Text { id: inspDuration; x: 18; y: 186; width: 254; height: 20; text: "—"; font.pixelSize: 13; font.weight: 400; color: "#374151" }

      Text { x: 18; y: 222; width: 70; height: 14; text: "Started"; font.pixelSize: 11; color: "#9CA3AF" }
      Text { id: inspStarted; x: 18; y: 238; width: 254; height: 20; text: "—"; font.pixelSize: 13; font.weight: 400; color: "#374151" }

      Text { x: 18; y: 274; width: 70; height: 14; text: "Owner"; font.pixelSize: 11; color: "#9CA3AF" }
      Text { id: inspOwner; x: 18; y: 290; width: 254; height: 20; text: "—"; font.pixelSize: 13; font.weight: 400; color: "#374151" }

      Rectangle {
        x: 18
        y: 326
        width: 254
        height: 1
        color: "#E5E7EB"
      }

      Text {
        id: inspHint
        x: 18
        y: 340
        width: 254
        height: 60
        text: "The pane reads the table's own row, so a sort never desynchronises the detail."
        font.pixelSize: 11
        font.weight: 400
        color: "#9CA3AF"
        wrapMode: "wordWrap"
        lineHeight: 1.5
      }
    }

    // ── Log strip ────────────────────────────────────────────────────
    Rectangle {
      id: logStrip
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.bottom: parent.bottom
      anchors.leftMargin: 250
      anchors.bottomMargin: 30
      height: 82
      color: "#0F172A"

      Text {
        x: 18
        y: 8
        width: 160
        height: 14
        text: "ACTIVITY"
        font.pixelSize: 11
        font.weight: 700
        color: "#64748B"
      }

      Text { id: log0; x: 18; y: 26; width: 990; height: 12; text: ""; font.pixelSize: 11; font.weight: 400; color: "#94A3B8" }
      Text { id: log1; x: 18; y: 38; width: 990; height: 12; text: ""; font.pixelSize: 11; font.weight: 400; color: "#94A3B8" }
      Text { id: log2; x: 18; y: 50; width: 990; height: 12; text: ""; font.pixelSize: 11; font.weight: 400; color: "#94A3B8" }
    }

    // ── Status bar ───────────────────────────────────────────────────
    StatusBar {
      id: statusBar
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.bottom: parent.bottom
      height: 30
    }

    Snackbar {
      id: snackbar
      anchors.left: parent.left
      anchors.bottom: parent.bottom
      anchors.leftMargin: 24
      anchors.bottomMargin: 100
      width: 360
      height: 44
    }
  }
}
