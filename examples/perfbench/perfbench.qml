// PerfBench — matched Flutter parity scene (desktop, 1280x900).
// Same geometry/text/animation in the Flutter twin. A ticker (wired in Go /
// driven by AnimationController in Flutter) moves the highlight card around
// a small orbit and advances the progress bars every frame, so most of the
// window repaints continuously. The list is virtualised in both.
Window {
  id: root
  width: 1280
  height: 900
  color: "#F4F1EA"

  Rectangle {
    id: page
    anchors.fill: parent
    color: "#F4F1EA"

    // Header
    Rectangle { x: 0; y: 0; width: 1280; height: 56; color: "#FFFFFF"
      Rectangle { x: 0; y: 55; width: 1280; height: 1; color: "#E3DED2" }
      Text { x: 20; y: 16; width: 400; height: 24; text: "PerfBench — parity scene"; font.pixelSize: 16; font.weight: 700; color: "#14243C" }
      Text { id: fpsHud; x: 1030; y: 18; width: 230; height: 20; text: "fps —"; font.pixelSize: 13; color: "#5A6B7C"; horizontalAlignment: "right" }
    }

    // Left: virtualised list (200 rows, delegate).
    ListView {
      id: list
      x: 20; y: 76; width: 430; height: 760
      rowHeight: 56
      model: __ROWS__
      delegate: Rectangle {
        height: 56
        color: "#FFFFFF"
        Rectangle { x: 0; y: 55; width: 430; height: 1; color: "#EDE7DA" }
        Text { x: 14; y: 7; width: 300; height: 20; text: model.title; elide: true; font.pixelSize: 14; font.weight: 700; color: "#14243C" }
        Text { x: 14; y: 29; width: 300; height: 16; text: model.subtitle; elide: true; font.pixelSize: 11; color: "#6C7A89" }
        Text { x: 372; y: 14; width: 44; height: 28; text: model.value; font.pixelSize: 13; font.weight: 700; color: "#2C7BB6"; horizontalAlignment: "right" }
      }
    }

    // Cards grid (right, top): 3x3 rounded cards with text.
    Rectangle {
      id: card0
      x: 474; y: 76; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Revenue"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "$128,430"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "+2.4% this week"; font.pixelSize: 11; color: "#3E9B6A" }
    }
    Rectangle {
      id: card1
      x: 736; y: 76; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Latency p95"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "42 ms"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "rolling 10 min"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card2
      x: 998; y: 76; width: 262; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Active users"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "$9,812"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "across 4 regions"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card3
      x: 474; y: 198; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Deploys"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "37"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "last 7 days"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card4
      x: 736; y: 198; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Errors"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "0.03%"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "budget 0.1%"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card5
      x: 998; y: 198; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Cache hit"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "98.2%"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "edge + origin"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card6
      x: 474; y: 320; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Throughput"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "812 rps"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "peak 1,204"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card7
      x: 736; y: 320; width: 250; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Queue depth"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "128"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "oldest 42s"; font.pixelSize: 11; color: "#6C7A89" }
    }
    Rectangle {
      id: card8
      x: 998; y: 320; width: 262; height: 110; radius: 12; color: "#FFFFFF"; border.width: 1; border.color: "#D9D2C2"
      Text { x: 16; y: 14; width: 218; height: 20; text: "Uptime"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 38; width: 218; height: 30; text: "99.98%"; font.pixelSize: 24; font.weight: 700; color: "#14243C" }
      Text { x: 16; y: 74; width: 218; height: 16; text: "30 days"; font.pixelSize: 11; color: "#6C7A89" }
    }

    // Gradient panel + progress (right, below cards). The Go ticker moves
    // #moveBox and #barFill every frame.
    Rectangle {
      id: sky
      x: 474; y: 452; width: 786; height: 150; radius: 14
      gradient: { from: "#7FC0E8", to: "#EAF7FC", angle: 180 }
      Text { x: 20; y: 16; width: 400; height: 20; text: "Gradient + moving box"; font.pixelSize: 13; font.weight: 700; color: "#14243C" }
      Rectangle { id: moveBox; x: 40; y: 52; width: 72; height: 64; radius: 10; color: "#E4529E" }
      Rectangle { x: 20; y: 128; width: 746; height: 6; radius: 3; color: "#BFD9E8" }
      Rectangle { id: barFill; x: 20; y: 128; width: 200; height: 6; radius: 3; color: "#2C7BB6" }
    }

    // Bottom strip: second list row + footer text.
    Rectangle { x: 474; y: 618; width: 786; height: 1; color: "#E3DED2" }
    Text { x: 474; y: 634; width: 786; height: 18; text: "Virtualised list (200 rows) · 9 cards · gradient · moving highlight"; font.pixelSize: 12; color: "#6C7A89" }
    Text { id: frameTxt; x: 474; y: 660; width: 786; height: 18; text: "frame 0"; font.pixelSize: 12; color: "#6C7A89" }
  }
}
