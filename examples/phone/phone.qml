// A phone screen in the web, non-enterprise idiom.
//
// The shell is the toolkit's mobile one (TopAppBar + NavigationBar); the page
// inside it is composed the way the landing/docs scenes are: Rectangles with
// explicit geometry, gradients, cards, and type. Go owns the frames and the
// safe area (see layout in main.go), so the same scene reflows from 360 px to
// a tablet without a desktop layout manager.
Window {
  id: root
  width: 360
  height: 640
  color: "#F4F6FB"

  Rectangle {
    id: page
    anchors.fill: parent
    color: "#F4F6FB"

    TopAppBar {
      id: appBar
      x: 0
      y: 0
      width: 360
      height: 56
    }

    ScrollView {
      id: scroller
      x: 0
      y: 56
      width: 360
      height: 520
      frameless: true
      contentWidth: 360
      contentHeight: 836

      Rectangle {
        id: content
        width: 360
        height: 836
        color: "#F4F6FB"

        // ── Hero card ────────────────────────────────────────────────────
        Rectangle {
          id: hero
          x: 16
          y: 12
          width: 328
          height: 180
          radius: 20
          shadow: "card"
          gradient: { from: "#4F46E5", via: "#6D5EF5", to: "#8B7CFF", angle: 135 }

          Text {
            id: heroLabel
            x: 18
            y: 18
            width: 260
            height: 18
            text: "Portfolio value"
            font.pixelSize: 11
            font.weight: 500
            color: "#E0E7FF"
          }

          Text {
            id: heroAmount
            x: 18
            y: 40
            width: 292
            height: 40
            text: "$128,430.20"
            font.pixelSize: 30
            font.weight: 700
            color: "#FFFFFF"
          }

          Text {
            id: heroDelta
            x: 18
            y: 84
            width: 292
            height: 18
            text: "+2.4% today · $3,012.40"
            font.pixelSize: 11
            font.weight: 500
            color: "#D1FAE5"
          }

          Rectangle {
            id: buyChip
            x: 18
            y: 126
            width: 100
            height: 36
            radius: 18
            color: "#FFFFFF"
            opacity: 0.18
            clickable: true
            cursor: "pointing"

            Text { id: buyLabel
              x: 0
              y: 0
              width: 100
              height: 36
              text: "Buy"
              font.pixelSize: 12
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: sellChip
            x: 128
            y: 126
            width: 100
            height: 36
            radius: 18
            color: "#00000000"
            border.width: 1
            border.color: "#FFFFFF"
            clickable: true
            cursor: "pointing"

            Text { id: sellLabel
              x: 0
              y: 0
              width: 100
              height: 36
              text: "Sell"
              font.pixelSize: 12
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: syncChip
            x: 238
            y: 126
            width: 72
            height: 36
            radius: 18
            color: "#FFFFFF"
            opacity: 0.12
            clickable: true
            cursor: "pointing"

            Text { id: syncLabel
              x: 0
              y: 0
              width: 72
              height: 36
              text: "Sync"
              font.pixelSize: 12
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }

        // ── Quick actions ────────────────────────────────────────────────
        Rectangle {
          id: quickRow
          x: 16
          y: 204
          width: 328
          height: 88
          radius: 18
          color: "#FFFFFF"
          shadow: "card"

          Rectangle {
            id: actSend
            x: 0
            y: 0
            width: 109
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle { id: actSendIcon
              x: 43
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "#EEF2FF"

              Text {
                x: 0
                y: 0
                width: 24
                height: 24
                text: "+"
                font.pixelSize: 15
                font.weight: 600
                color: "#4F46E5"
                horizontalAlignment: "center"
                verticalAlignment: "center"
              }
            }

            Text { id: actSendLabel
              x: 0
              y: 46
              width: 109
              height: 16
              text: "Send"
              font.pixelSize: 10
              font.weight: 500
              color: "#475569"
              horizontalAlignment: "center"
            }
          }

          Rectangle {
            id: actRequest
            x: 109
            y: 0
            width: 109
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle { id: actRequestIcon
              x: 43
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "#EEF2FF"

              Text {
                x: 0
                y: 0
                width: 24
                height: 24
                text: "-"
                font.pixelSize: 15
                font.weight: 600
                color: "#4F46E5"
                horizontalAlignment: "center"
                verticalAlignment: "center"
              }
            }

            Text { id: actRequestLabel
              x: 0
              y: 46
              width: 109
              height: 16
              text: "Request"
              font.pixelSize: 10
              font.weight: 500
              color: "#475569"
              horizontalAlignment: "center"
            }
          }

          Rectangle {
            id: actScan
            x: 218
            y: 0
            width: 110
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle {
              id: actScanIcon
              x: 43
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "#EEF2FF"

              Rectangle {
                x: 6
                y: 6
                width: 12
                height: 12
                radius: 2
                color: "#00000000"
                border.width: 1
                border.color: "#4F46E5"
              }

              Rectangle {
                x: 9
                y: 11
                width: 6
                height: 2
                color: "#4F46E5"
              }
            }

            Text { id: actScanLabel
              x: 0
              y: 46
              width: 110
              height: 16
              text: "Scan"
              font.pixelSize: 10
              font.weight: 500
              color: "#475569"
              horizontalAlignment: "center"
            }
          }
        }

        // ── Activity ─────────────────────────────────────────────────────
        Text {
          id: activityTitle
          x: 18
          y: 308
          width: 200
          height: 20
          text: "Recent activity"
          font.pixelSize: 13
          font.weight: 600
          color: "#14243C"
        }

        Rectangle {
          id: seeAllBox
          x: 272
          y: 306
          width: 72
          height: 24
          color: "#00000000"
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 72
            height: 24
            text: "See all"
            font.pixelSize: 10
            font.weight: 600
            color: "#4F46E5"
            horizontalAlignment: "right"
            verticalAlignment: "center"
          }
        }

        Rectangle {
          id: row1
          x: 16
          y: 336
          width: 328
          height: 60
          radius: 14
          color: "#FFFFFF"
          clickable: true
          cursor: "pointing"

          Rectangle {
            x: 12
            y: 12
            width: 36
            height: 36
            radius: 18
            color: "#EEF2FF"

            Text {
              x: 0
              y: 0
              width: 36
              height: 36
              text: "A"
              font.pixelSize: 13
              font.weight: 700
              color: "#4F46E5"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: row1Name
            x: 60
            y: 10
            width: 190
            height: 18
            text: "Apple Inc."
            font.pixelSize: 11
            font.weight: 600
            color: "#14243C"
          }

          Text { id: row1Sub
            x: 60
            y: 30
            width: 190
            height: 14
            text: "Market buy · 2 shares"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
          }

          Text {
            id: row1Amount
            x: 246
            y: 10
            width: 70
            height: 18
            text: "+$420.10"
            font.pixelSize: 11
            font.weight: 600
            color: "#059669"
            horizontalAlignment: "right"
          }

          Text { id: row1Date
            x: 246
            y: 30
            width: 70
            height: 14
            text: "Today"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
            horizontalAlignment: "right"
          }
        }

        Rectangle {
          id: row2
          x: 16
          y: 404
          width: 328
          height: 60
          radius: 14
          color: "#FFFFFF"
          clickable: true
          cursor: "pointing"

          Rectangle {
            x: 12
            y: 12
            width: 36
            height: 36
            radius: 18
            color: "#FEF3C7"

            Text {
              x: 0
              y: 0
              width: 36
              height: 36
              text: "T"
              font.pixelSize: 13
              font.weight: 700
              color: "#B45309"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: row2Name
            x: 60
            y: 10
            width: 190
            height: 18
            text: "Tesla"
            font.pixelSize: 11
            font.weight: 600
            color: "#14243C"
          }

          Text { id: row2Sub
            x: 60
            y: 30
            width: 190
            height: 14
            text: "Limit sell · 1 share"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
          }

          Text {
            id: row2Amount
            x: 246
            y: 10
            width: 70
            height: 18
            text: "+$86.40"
            font.pixelSize: 11
            font.weight: 600
            color: "#059669"
            horizontalAlignment: "right"
          }

          Text { id: row2Date
            x: 246
            y: 30
            width: 70
            height: 14
            text: "Today"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
            horizontalAlignment: "right"
          }
        }

        Rectangle {
          id: row3
          x: 16
          y: 472
          width: 328
          height: 60
          radius: 14
          color: "#FFFFFF"
          clickable: true
          cursor: "pointing"

          Rectangle {
            x: 12
            y: 12
            width: 36
            height: 36
            radius: 18
            color: "#DCFCE7"

            Text {
              x: 0
              y: 0
              width: 36
              height: 36
              text: "S"
              font.pixelSize: 13
              font.weight: 700
              color: "#047857"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: row3Name
            x: 60
            y: 10
            width: 190
            height: 18
            text: "Shoprite"
            font.pixelSize: 11
            font.weight: 600
            color: "#14243C"
          }

          Text { id: row3Sub
            x: 60
            y: 30
            width: 190
            height: 14
            text: "Dividend · 12 shares"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
          }

          Text {
            id: row3Amount
            x: 246
            y: 10
            width: 70
            height: 18
            text: "+$18.00"
            font.pixelSize: 11
            font.weight: 600
            color: "#059669"
            horizontalAlignment: "right"
          }

          Text { id: row3Date
            x: 246
            y: 30
            width: 70
            height: 14
            text: "Yesterday"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
            horizontalAlignment: "right"
          }
        }

        Rectangle {
          id: row4
          x: 16
          y: 540
          width: 328
          height: 60
          radius: 14
          color: "#FFFFFF"
          clickable: true
          cursor: "pointing"

          Rectangle {
            x: 12
            y: 12
            width: 36
            height: 36
            radius: 18
            color: "#E0F2FE"

            Text {
              x: 0
              y: 0
              width: 36
              height: 36
              text: "N"
              font.pixelSize: 13
              font.weight: 700
              color: "#0369A1"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: row4Name
            x: 60
            y: 10
            width: 190
            height: 18
            text: "Nvidia"
            font.pixelSize: 11
            font.weight: 600
            color: "#14243C"
          }

          Text { id: row4Sub
            x: 60
            y: 30
            width: 190
            height: 14
            text: "Market buy · 3 shares"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
          }

          Text {
            id: row4Amount
            x: 246
            y: 10
            width: 70
            height: 18
            text: "+$212.75"
            font.pixelSize: 11
            font.weight: 600
            color: "#059669"
            horizontalAlignment: "right"
          }

          Text { id: row4Date
            x: 246
            y: 30
            width: 70
            height: 14
            text: "Yesterday"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
            horizontalAlignment: "right"
          }
        }

        Rectangle {
          id: row5
          x: 16
          y: 608
          width: 328
          height: 60
          radius: 14
          color: "#FFFFFF"
          clickable: true
          cursor: "pointing"

          Rectangle {
            x: 12
            y: 12
            width: 36
            height: 36
            radius: 18
            color: "#FCE7F3"

            Text {
              x: 0
              y: 0
              width: 36
              height: 36
              text: "M"
              font.pixelSize: 13
              font.weight: 700
              color: "#BE185D"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: row5Name
            x: 60
            y: 10
            width: 190
            height: 18
            text: "Microsoft"
            font.pixelSize: 11
            font.weight: 600
            color: "#14243C"
          }

          Text { id: row5Sub
            x: 60
            y: 30
            width: 190
            height: 14
            text: "Market sell · 2 shares"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
          }

          Text {
            id: row5Amount
            x: 246
            y: 10
            width: 70
            height: 18
            text: "-$94.20"
            font.pixelSize: 11
            font.weight: 600
            color: "#DC2626"
            horizontalAlignment: "right"
          }

          Text { id: row5Date
            x: 246
            y: 30
            width: 70
            height: 14
            text: "Mon"
            font.pixelSize: 9
            font.weight: 400
            color: "#94A3B8"
            horizontalAlignment: "right"
          }
        }

        // ── A card that only fits below the fold ─────────────────────────
        Rectangle {
          id: promo
          x: 16
          y: 696
          width: 328
          height: 120
          radius: 18
          color: "#FFFFFF"
          shadow: "card"

          Text {
            x: 16
            y: 16
            width: 240
            height: 18
            text: "Learn while you trade"
            font.pixelSize: 12
            font.weight: 600
            color: "#14243C"
          }

          Text { id: promoBody
            x: 16
            y: 40
            width: 280
            height: 36
            text: "Five-minute lessons on risk, orders and reading a balance sheet."
            font.pixelSize: 10
            font.weight: 400
            color: "#64748B"
            lineHeight: 1.3
            wrapMode: "word"
          }

          Rectangle {
            id: learnChip
            x: 16
            y: 82
            width: 92
            height: 28
            radius: 14
            color: "#EEF2FF"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 92
              height: 28
              text: "Start lesson"
              font.pixelSize: 9
              font.weight: 600
              color: "#4F46E5"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }
      }
    }

    NavigationBar {
      id: nav
      x: 0
      y: 576
      width: 360
      height: 64
    }

    Rectangle {
      id: toast
      x: 16
      y: 500
      width: 328
      height: 44
      radius: 12
      color: "#14243C"
      visible: false

      Text {
        id: toastText
        x: 14
        y: 0
        width: 300
        height: 44
        text: ""
        font.pixelSize: 10
        font.weight: 500
        color: "#FFFFFF"
        verticalAlignment: "center"
      }
    }
  }
}
