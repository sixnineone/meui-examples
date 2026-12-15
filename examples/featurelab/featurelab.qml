// FeatureLab — showcase + manual test surface for the recent toolkit
// features, one tab each:
//
//   Motion   — Qt-QML animations: Number/Color/Property, Sequential/
//              Parallel, Behavior, State+Transition, transforms.
//   Gestures — pinch scale, double-tap, drag (Go-wired targets).
//   Scroll   — clamping vs bouncing ScrollPhysics lists.
//   Text     — input types (email/number/password/phone/url/pin),
//              double-tap word select, selection handles.
//   Filter   — colour-matrix filters on swatches + native WebView.
//   Locale   — locale-aware SpinBoxes + persisted-state round trip.
//
// SIZED LIKE THE DEVICE DEMO: explicit widths/heights everywhere
// (the layout package ignores Layout.fillWidth for sizing), 360-wide
// design fitted by the window's cover-fit + safe-area insets.

Window {
  id: root
  width: 360
  height: 640
  color: "#1b1b24"

  VStack {
    anchors.fill: parent
    spacing: 0
    margins: 0

    StatusBar {
      id: labStatus
      Layout.fillWidth: true
      sections: ["FeatureLab", "motion · gestures · scroll", ""]
      height: 22
    }

    TopAppBar {
      id: labAppBar
      Layout.fillWidth: true
    }

    HStack {
      id: labContentRow
      Layout.fillWidth: true
      Layout.fillHeight: true
      spacing: 0

      NavigationRail {
        id: labRail
        visible: false
        width: 80
      }

      TabPanel {
        id: labPages
        Layout.fillWidth: true
        Layout.fillHeight: true

        // ── Motion ───────────────────────────────────────────────────────
        Tab {
          title: "Motion"
          ScrollPane {
            id: pane0
            Layout.fillWidth: true
            Layout.fillHeight: true
            VStack {
              width: 336
              height: 1150
              spacing: 10
              margins: 12

              Label { text: "NumberAnimation + Behavior"; width: 250; height: 20 }
              // Behavior: the width change animates implicitly when the
              // Go-wired button sets `animBoxWidth` via binding.
              Rectangle {
                id: animBox
                width: 120; height: 44; radius: 10; color: "#3949ab"
                Behavior on width { NumberAnimation { duration: 450; easing.type: Easing.OutCubic } }
              }
              HStack { spacing: 8; height: 36
                Button { id: btnGrow; text: "Grow"; width: 88; height: 36 }
                Button { id: btnShrink; text: "Shrink"; width: 88; height: 36 }
              }

              Label { text: "SequentialAnimation (opacity pulse)"; width: 300; height: 20 }
              Rectangle {
                id: pulseBox
                width: 200; height: 44; radius: 10; color: "#00897b"; opacity: 1.0
                SequentialAnimation on opacity {
                  loops: -1
                  NumberAnimation { to: 0.25; duration: 700; easing.type: Easing.InOutQuad }
                  PauseAnimation { duration: 150 }
                  NumberAnimation { to: 1.0; duration: 700; easing.type: Easing.InOutQuad }
                }
              }

              Label { text: "ParallelAnimation (move + rotate)"; width: 300; height: 20 }
              Rectangle {
                id: orbitBox
                x: 0; y: 0
                width: 56; height: 56; radius: 28; color: "#fb8c00"
                transformOrigin: "center"
                ParallelAnimation on x {
                  loops: -1
                  NumberAnimation { to: 150; duration: 1600; easing.type: Easing.InOutQuad }
                  NumberAnimation { to: 0; duration: 1600; easing.type: Easing.InOutQuad }
                }
              }
              Rectangle {
                width: 250; height: 64; color: "#00000000"
                Rectangle {
                  id: orbitSpin
                  x: 10; y: 4; width: 56; height: 56; radius: 28; color: "#8e24aa"
                  transformOrigin: "center"
                  ParallelAnimation on rotation {
                    loops: -1
                    NumberAnimation { to: 360; duration: 3000 }
                  }
                }
                Label { text: "rotation loops on the dot above"; width: 170; height: 18; x: 76; y: 22 }
              }

              Label { text: "ColorAnimation (tap the row)"; width: 250; height: 20 }
              Rectangle {
                id: colorBox
                width: 236; height: 56; radius: 10; color: "#c62828"
                clickable: true; cursor: "pointing"
                Text { text: "tap to cycle colour"; width: 236; height: 56; horizontalAlignment: "center"; verticalAlignment: "center"; font.pixelSize: 14; color: "#ffffff" }
              }

              Label { text: "State + Transition (tap to toggle)"; width: 300; height: 20 }
              Rectangle {
                id: stateBox
                width: 120; height: 60; radius: 12; color: "#546e7a"
                clickable: true; cursor: "pointing"
                Text { id: stateLabel; text: "normal"; width: 120; height: 60; horizontalAlignment: "center"; verticalAlignment: "center"; font.pixelSize: 14; color: "#ffffff" }
                states: [
                  State { name: "big"; PropertyChanges { target: stateBox; width: 236; height: 92 } }
                ]
                transitions: [
                  Transition {
                    NumberAnimation { properties: "width"; duration: 350; easing.type: Easing.OutBack }
                    ColorAnimation { properties: "color"; duration: 350 }
                  }
                ]
              }

              Label { text: "scale / opacity transforms"; width: 250; height: 20 }
              HStack { spacing: 10; height: 70
                Rectangle { id: scaleBox; width: 64; height: 64; radius: 12; color: "#3949ab"; scale: 1.0; transformOrigin: "center" }
                Rectangle { id: fadeBox; width: 64; height: 64; radius: 12; color: "#00897b"; opacity: 0.45 }
                Rectangle { id: rotBox; width: 64; height: 64; radius: 12; color: "#fb8c00"; rotation: 24; transformOrigin: "center" }
              }
              HStack { spacing: 8; height: 36
                Button { id: btnScale; text: "Scale ×1.5"; width: 100; height: 36 }
                Button { id: btnFade; text: "Fade toggle"; width: 100; height: 36 }
              }
            }
          }
        }

        // ── Gestures ─────────────────────────────────────────────────────
        Tab {
          title: "Gestures"
          ScrollPane {
            id: pane1
            Layout.fillWidth: true
            Layout.fillHeight: true
            VStack {
              width: 336
              height: 900
              spacing: 10
              margins: 12

              Label { text: "Pinch to scale · drag the box (one finger)"; width: 320; height: 20 }
              PinchPad {
                id: pinchPad
                width: 320; height: 220
                label: "pinch me"
              }
              Label { id: pinchReadout; text: "scale: 1.00"; width: 250; height: 18 }

              Label { text: "Double-tap to reset colour"; width: 250; height: 20 }
              TapBox { id: dtapBox; width: 236; height: 64; label: "double-tap me"; color: "#c62828" }
              Label { id: dtapReadout; text: "double-taps: 0"; width: 250; height: 18 }

              Label { id: dragReadout; text: "drag the box above — settle position reports here"; width: 320; height: 18 }
            }
          }
        }

        // ── Scroll ───────────────────────────────────────────────────────
        Tab {
          title: "Scroll"
          VStack {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 10
            margins: 12

            Label { text: "Bouncing (elastic overscroll)"; width: 300; height: 20 }
            ListView {
              id: bounceList
              width: 320; height: 210
              scrollPhysics: "bouncing"
              model: ["0 · Pull past the top…", "1 · …release, watch it spring back", "2 · Rows scroll normally", "3 · Fling carries momentum", "4 · Row five", "5 · Row six", "6 · Row seven", "7 · Row eight", "8 · Near the end", "9 · Last row"]
              delegate: Rectangle {
                height: 34; color: "#00000000"
                Text { x: 10; y: 8; width: 290; height: 18; text: model; font.pixelSize: 13; color: "#e0e0e0" }
              }
            }

            Label { text: "Clamping (hard stops)"; width: 300; height: 20 }
            ListView {
              id: clampList
              width: 320; height: 210
              scrollPhysics: "clamping"
              model: ["0 · Hard edge, no overscroll", "1 · Drag stops dead at the ends", "2 · Rows scroll normally", "3 · Fling carries momentum", "4 · Row five", "5 · Row six", "6 · Row seven", "7 · Row eight", "8 · Near the end", "9 · Last row"]
              delegate: Rectangle {
                height: 34; color: "#00000000"
                Text { x: 10; y: 8; width: 290; height: 18; text: model; font.pixelSize: 13; color: "#e0e0e0" }
              }
            }
          }
        }

        // ── Text lab ─────────────────────────────────────────────────────
        Tab {
          title: "Text"
          ScrollPane {
            id: pane2
            Layout.fillWidth: true
            Layout.fillHeight: true
            VStack {
              width: 336
              height: 1240
              spacing: 10
              margins: 12

              Label { text: "Keyboard types (tap, watch the IME)"; width: 320; height: 20 }

              Label { text: "email"; width: 250; height: 16 }
              TextField { id: tfEmail; width: 320; height: 44; inputType: "email"; placeholderText: "name@example.com" }

              Label { text: "number / decimal"; width: 250; height: 16 }
              TextField { id: tfNumber; width: 320; height: 44; inputType: "number"; placeholderText: "12.50" }



              Label { text: "password (echo toggle)"; width: 250; height: 16 }
              TextField { id: tfPassword; width: 320; height: 44; inputType: "password"; placeholderText: "password" }

              Label { text: "pin"; width: 250; height: 16 }
              TextField { id: tfPin; width: 320; height: 44; inputType: "pin"; placeholderText: "PIN" }


              Label { text: "phone"; width: 250; height: 16 }
              TextField { id: tfPhone; width: 320; height: 44; inputType: "phone"; placeholderText: "+27 …" }

              Label { text: "url"; width: 250; height: 16 }
              TextField { id: tfUrl; width: 320; height: 44; inputType: "url"; placeholderText: "https://…" }

              Label { text: "Double-tap a word to select it; drag handles"; width: 320; height: 18 }
              TextArea {
                id: taWords
                width: 320; height: 120
                text: "The quick brown fox jumps over the lazy dog. Double-tap any word here, then drag the selection handles to adjust the range."
              }

              Label { id: textReadout; text: "selection: —"; width: 320; height: 18 }
              Button { id: btnShowSelection; text: "Report selection"; width: 160; height: 36 }
            }
          }
        }

        // ── Filter + WebView ─────────────────────────────────────────────
        Tab {
          title: "Filter"
          ScrollPane {
            id: pane3
            Layout.fillWidth: true
            Layout.fillHeight: true
            VStack {
              width: 336
              height: 1960
              spacing: 10
              margins: 12

              Label { text: "Colour-matrix filters (live)"; width: 300; height: 20 }
              HStack { spacing: 8; height: 64
                FilterSwatch { id: filtRed; width: 100; height: 64; color: "#d32f2f"; filter: "none" }
                FilterSwatch { id: filtGreen; width: 100; height: 64; color: "#388e3c"; filter: "none" }
                FilterSwatch { id: filtBlue; width: 100; height: 64; color: "#1976d2"; filter: "none" }
              }
              HStack { spacing: 8; height: 36
                Button { id: btnGray; text: "Grayscale"; width: 104; height: 36 }
                Button { id: btnTint; text: "Tint amber"; width: 104; height: 36 }
                Button { id: btnClearFilter; text: "Clear"; width: 88; height: 36 }
              }
              Label { id: filterReadout; text: "filter: none"; width: 300; height: 18 }

              Label { text: "Path clip (diamond ClipPath planes)"; width: 320; height: 20 }
              ClipDiamond {
                id: clipDemo
                width: 320; height: 120
                label: "clipped by diamond planes"
              }

              Label { text: "Native WebView"; width: 250; height: 20 }
              WebView {
                id: labWeb
                width: 320; height: 190
                url: "https://example.com/"
                placeholder: "WebView (Android)"
              }
              HStack { spacing: 8; height: 36
                Button { id: btnWebReload; text: "Reload"; width: 104; height: 36 }
                Button { id: btnWebBack; text: "Back"; width: 88; height: 36 }
              }
              Label { id: webReadout; text: "web: idle"; width: 320; height: 18 }

              Label { text: "Native view (framework Button by class name)"; width: 320; height: 20 }
              NativeView {
                id: labNative
                width: 320; height: 64
                className: "android.widget.Button"
                placeholder: "NativeView (Android)"
              }

              Label { text: "Map (Play Services when linked)"; width: 320; height: 20 }
              MapView {
                id: labMap
                width: 320; height: 180
                placeholder: "Map (no Play Services on this build)"
              }

              Label { text: "Camera preview"; width: 250; height: 20 }
              CameraPreview {
                id: labCam
                width: 320; height: 240
                facing: "back"
                placeholder: "Camera (Android, permission needed)"
              }
            }
          }
        }

        // ── Locale + persistence ─────────────────────────────────────────
        Tab {
          title: "Locale"
          ScrollPane {
            id: pane4
            Layout.fillWidth: true
            Layout.fillHeight: true
            VStack {
              width: 336
              height: 1180
              spacing: 10
              margins: 12

              Label { text: "Locale-aware SpinBoxes"; width: 300; height: 20 }

              Label { text: "en-US — 1,234,567.89"; width: 300; height: 16 }
              SpinBox { id: spUS; width: 320; height: 40; minimumValue: 0; maximumValue: 100000000; value: 1234567.50; decimals: 2 }

              Label { text: "de-DE — 1.234.567,89"; width: 300; height: 16 }
              SpinBox { id: spDE; width: 320; height: 40; minimumValue: 0; maximumValue: 100000000; value: 1234567.50; decimals: 2 }

              Label { text: "en-IN — 12,34,567.89 (Indian grouping)"; width: 320; height: 16 }
              SpinBox { id: spIN; width: 320; height: 40; minimumValue: 0; maximumValue: 100000000; value: 1234567.50; decimals: 2 }

              Label { text: "ja-JP — ¥1,234,568"; width: 300; height: 16 }
              SpinBox { id: spJP; width: 320; height: 40; minimumValue: 0; maximumValue: 100000000; value: 1234567.50; decimals: 0 }

              Label { text: "State persistence round trip"; width: 300; height: 20 }
              Label { text: "Type below, switch tabs, relaunch the app — the text returns (STATE-1)."; width: 320; height: 34 }
              TextField { id: tfPersist; width: 320; height: 44; placeholderText: "type something durable…" }
              Switch { id: swPersist; checked: true; width: 56; height: 28 }
              Slider { id: slPersist; width: 320; height: 28; value: 65 }
              Label { id: persistReadout; text: "persisted: —"; width: 320; height: 18 }
              Button { id: btnSaveNow; text: "Save state now"; width: 160; height: 36 }

              Label { text: "Multi-window state (STATE-1)"; width: 300; height: 20 }
              Label { text: "Open a second window, type in it, save, relaunch — both windows restore (multi envelope)."; width: 320; height: 34 }
              Button { id: btnOpenSecondary; text: "Open secondary window"; width: 220; height: 36 }
              Label { id: secondaryReadout; text: "secondary: not opened"; width: 320; height: 18 }

              Label { text: "Renderer raster mode"; width: 300; height: 20 }
              Label { id: rasterReadout; text: "raster: —"; width: 320; height: 18 }
              Label { text: "Plugins (PLUG-1 registry)"; width: 300; height: 20 }
              Label { id: pluginReadout; text: "plugins: —"; width: 320; height: 18 }
            }
          }
        }
      }
    }
  }
}
