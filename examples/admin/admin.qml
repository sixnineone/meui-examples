// Team admin — the dark enterprise counterpart to the ops console.
//
// A responsive navigation rail, a top bar with search, role filter and the primary action,
// a member table that drives a detail pane, and an invite dialog drawn as an in-scene
// overlay (so a headless shot can show it).
Window {
  id: root
  width: 1280
  height: 800
  color: "#202020"

  Rectangle {
    id: page
    anchors.fill: parent
    color: "#202020"

    // ── Navigation rail ─────────────────────────────────────────────
    Rectangle {
      anchors.left: parent.left
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.bottomMargin: 30
      width: 72
      color: "#232323"
    }

    NavigationRail {
      id: rail
      x: 0
      y: 0
      width: 72
      height: 620
      selected: 1
    }

    // ── Top bar ─────────────────────────────────────────────────────
    Text {
      id: pageTitle
      x: 104
      y: 30
      width: 400
      height: 32
      text: "Members"
      font.pixelSize: 22
      font.weight: 700
      color: "#FFFFFF"
    }

    Text {
      x: 104
      y: 62
      width: 400
      height: 18
      text: "atlas · one team, one workspace"
      font.pixelSize: 12
      font.weight: 400
      color: "#A6A6A6"
    }

    Rectangle {
      anchors.left: parent.left
      anchors.right: parent.right
      y: 88
      height: 1
      color: "#3A3A3A"
    }

    TextField {
      id: searchField
      anchors.right: parent.right
      anchors.rightMargin: 298
      y: 30
      width: 200
      height: 36
      placeholderText: "Search name or email"
    }

    ComboBox {
      id: roleFilter
      anchors.right: parent.right
      anchors.rightMargin: 156
      y: 30
      width: 130
      height: 36
      placeholderText: "All roles"
    }

    Button {
      id: inviteButton
      anchors.right: parent.right
      anchors.rightMargin: 24
      y: 28
      width: 120
      height: 40
      text: "Invite"
    }

    // ── Members table ───────────────────────────────────────────────
    Rectangle {
      id: tableCard
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.leftMargin: 104
      anchors.rightMargin: 336
      anchors.topMargin: 104
      anchors.bottomMargin: 46
      radius: 8
      color: "#2B2B2B"
      border.width: 1
      border.color: "#3A3A3A"

      Text {
        x: 20
        y: 18
        width: 200
        height: 18
        text: "MEMBERS"
        font.pixelSize: 11
        font.weight: 700
        color: "#9A9A9A"
      }

      DataTable {
        id: membersTable
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.leftMargin: 16
        anchors.rightMargin: 16
        anchors.topMargin: 44
        anchors.bottomMargin: 16
        alternatingRows: true
        showHeader: true
        showGrid: false
      }
    }

    // ── Detail pane ─────────────────────────────────────────────────
    Rectangle {
      id: detailPane
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.bottom: parent.bottom
      anchors.rightMargin: 24
      anchors.topMargin: 104
      anchors.bottomMargin: 46
      width: 296
      radius: 8
      color: "#2B2B2B"
      border.width: 1
      border.color: "#3A3A3A"

      Text {
        x: 16
        y: 18
        width: 200
        height: 18
        text: "MEMBER"
        font.pixelSize: 11
        font.weight: 700
        color: "#9A9A9A"
      }

      Text {
        id: detailName
        x: 16
        y: 46
        width: 264
        height: 26
        text: "Select a member."
        font.pixelSize: 18
        font.weight: 400
        color: "#FFFFFF"
      }

      Text {
        id: detailRole
        x: 16
        y: 74
        width: 264
        height: 20
        text: ""
        font.pixelSize: 12
        font.weight: 400
        color: "#A6A6A6"
      }

      Rectangle {
        x: 16
        y: 110
        width: 264
        height: 1
        color: "#3A3A3A"
      }

      Text {
        x: 16
        y: 126
        width: 120
        height: 16
        text: "STATUS"
        font.pixelSize: 11
        font.weight: 700
        color: "#9A9A9A"
      }

      Text {
        id: detailStatus
        x: 16
        y: 144
        width: 264
        height: 20
        text: ""
        font.pixelSize: 13
        font.weight: 600
        color: "#FFFFFF"
      }

      Rectangle {
        x: 16
        y: 190
        width: 264
        height: 1
        color: "#3A3A3A"
      }

      Switch {
        id: billingSwitch
        x: 16
        y: 208
        width: 44
        height: 24
      }

      Text {
        x: 60
        y: 210
        width: 220
        height: 20
        text: "Can manage billing"
        font.pixelSize: 12
        font.weight: 400
        color: "#D6D6D6"
      }

      Button {
        id: saveButton
        x: 16
        y: 268
        width: 120
        height: 36
        text: "Save"
      }

      Button {
        id: removeButton
        x: 148
        y: 268
        width: 132
        height: 36
        text: "Remove"
      }

      Text {
        x: 16
        y: 326
        width: 264
        height: 80
        text: "Removing a member keeps their content and revokes their access."
        font.pixelSize: 11
        font.weight: 400
        color: "#8F8F8F"
        wrapMode: "wordWrap"
        lineHeight: 1.6
      }
    }

    // ── Status bar and snackbar ─────────────────────────────────────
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
      anchors.bottomMargin: 46
      width: 380
      height: 44
    }

    // ── Invite dialog: an in-scene overlay ──────────────────────────
    Rectangle {
      id: scrim
      anchors.fill: parent
      color: "#B3000000"
      z: 50
      visible: false
    }

    Rectangle {
      id: inviteDialog
      anchors.centerIn: parent
      width: 400
      height: 290
      radius: 14
      color: "#2B2B2B"
      border.width: 1
      border.color: "#4A4A4A"
      shadow: "card"
      z: 51
      visible: false

      Text {
        x: 24
        y: 22
        width: 340
        height: 26
        text: "Invite a teammate"
        font.pixelSize: 18
        font.weight: 700
        color: "#FFFFFF"
      }

      Text {
        x: 24
        y: 52
        width: 352
        height: 36
        text: "They get an email with a link to join this workspace as an editor."
        font.pixelSize: 12
        font.weight: 400
        color: "#A6A6A6"
        wrapMode: "wordWrap"
        lineHeight: 1.4
      }

      Text {
        x: 24
        y: 98
        width: 200
        height: 16
        text: "Work email"
        font.pixelSize: 11
        font.weight: 600
        color: "#B5B5B5"
      }

      TextField {
        id: inviteEmail
        x: 24
        y: 118
        width: 352
        height: 40
        placeholderText: "name@company.com"
      }

      Text {
        id: inviteError
        x: 24
        y: 162
        width: 352
        height: 16
        text: ""
        font.pixelSize: 11
        font.weight: 400
        color: "#F87171"
        visible: false
      }

      Button {
        id: cancelInvite
        x: 176
        y: 214
        width: 96
        height: 40
        text: "Cancel"
      }

      Button {
        id: sendInvite
        x: 280
        y: 214
        width: 96
        height: 40
        text: "Send"
      }
    }
  }
}
