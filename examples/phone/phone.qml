// A mobile portfolio screen that adapts to Android and iOS.
//
// The shell and the page composition change with the `-ui` flag; the theme
// preset supplies the platform's control styling (android-light / ios-light,
// or their dark variants). Go owns the frames, the safe area, the page switch
// and every behaviour; the QML is the surface.
Window {
  id: root
  width: 360
  height: 640
  color: "background"

  Rectangle {
    id: page
    anchors.fill: parent
    color: "background"

    // ── Android shell: a Material top app bar ───────────────────────────
    TopAppBar {
      id: appBar
      x: 0
      y: 0
      width: 360
      height: 56
    }

    // ── iOS shell: a large title, an avatar and an overflow control ──────
    Rectangle {
      id: iosHeader
      x: 0
      y: 0
      width: 360
      height: 116
      color: "background"
      visible: false

      Text {
        id: iosTitle
        x: 20
        y: 10
        width: 240
        height: 40
        text: "Portfolio"
        font.pixelSize: 32
        font.weight: 700
        color: "text"
      }

      Text {
        id: iosSubtitle
        x: 20
        y: 54
        width: 240
        height: 18
        text: "Tuesday, 2 December"
        font.pixelSize: 12
        font.weight: 400
        color: "secondary"
      }

      Rectangle {
        id: iosMore
        x: 256
        y: 22
        width: 36
        height: 36
        radius: 18
        color: "surface"
        clickable: true
        cursor: "pointing"

        Text {
          x: 0
          y: 0
          width: 36
          height: 36
          text: "..."
          font.pixelSize: 14
          font.weight: 700
          color: "secondary"
          horizontalAlignment: "center"
          verticalAlignment: "center"
        }
      }

      Rectangle {
        id: iosAvatar
        x: 300
        y: 18
        width: 44
        height: 44
        radius: 22
        color: "accent"
        clickable: true
        cursor: "pointing"

        Text {
          x: 0
          y: 0
          width: 44
          height: 44
          text: "S"
          font.pixelSize: 15
          font.weight: 700
          color: "#FFFFFF"
          horizontalAlignment: "center"
          verticalAlignment: "center"
        }
      }
    }

    // ══ Home ════════════════════════════════════════════════════════════
    ScrollView {
      id: homePage
      x: 0
      y: 56
      width: 360
      height: 520
      frameless: true
      contentWidth: 360
      contentHeight: 840

      Rectangle {
        id: homeContent
        width: 360
        height: 840
        color: "background"

        Rectangle {
          id: heroAndroid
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

            Text {
              id: buyLabel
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

            Text {
              id: sellLabel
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

            Text {
              id: syncLabel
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

        // The iOS balance card: a grouped surface, no gradient, a filled Buy
        // button and an outlined Add money button — the HIG idiom.
        Rectangle {
          id: heroIOS
          x: 16
          y: 12
          width: 328
          height: 180
          radius: 16
          color: "surface"
          border.width: 1
          border.color: "border"
          visible: false

          Text {
            id: iosHeroLabel
            x: 16
            y: 16
            width: 220
            height: 18
            text: "Total balance"
            font.pixelSize: 12
            font.weight: 500
            color: "secondary"
          }

          Text {
            id: iosHeroAmount
            x: 16
            y: 36
            width: 260
            height: 40
            text: "$128,430.20"
            font.pixelSize: 30
            font.weight: 700
            color: "text"
          }

          Text {
            id: iosHeroDelta
            x: 16
            y: 78
            width: 260
            height: 18
            text: "+2.4% today · $3,012.40"
            font.pixelSize: 11
            font.weight: 500
            color: "success"
          }

          Rectangle {
            id: iosBuy
            x: 16
            y: 122
            width: 140
            height: 40
            radius: 20
            color: "accent"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 140
              height: 40
              text: "Buy"
              font.pixelSize: 13
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: iosAdd
            x: 166
            y: 122
            width: 146
            height: 40
            radius: 20
            color: "#00000000"
            border.width: 1
            border.color: "border"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 146
              height: 40
              text: "Add money"
              font.pixelSize: 13
              font.weight: 500
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }

        Rectangle {
          id: quickRow
          x: 16
          y: 204
          width: 328
          height: 88
          radius: 16
          color: "surface"
          shadow: "card"

          Rectangle {
            id: actSend
            x: 0
            y: 0
            width: 82
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle {
              id: actSendIcon
              x: 29
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "background"

              Text {
                x: 0
                y: 0
                width: 24
                height: 24
                text: "+"
                font.pixelSize: 15
                font.weight: 600
                color: "accent"
                horizontalAlignment: "center"
                verticalAlignment: "center"
              }
            }

            Text {
              id: actSendLabel
              x: 0
              y: 46
              width: 82
              height: 16
              text: "Send"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
            }
          }

          Rectangle {
            id: actRequest
            x: 82
            y: 0
            width: 82
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle {
              id: actRequestIcon
              x: 29
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "background"

              Text {
                x: 0
                y: 0
                width: 24
                height: 24
                text: "-"
                font.pixelSize: 15
                font.weight: 600
                color: "accent"
                horizontalAlignment: "center"
                verticalAlignment: "center"
              }
            }

            Text {
              id: actRequestLabel
              x: 0
              y: 46
              width: 82
              height: 16
              text: "Request"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
            }
          }

          Rectangle {
            id: actScan
            x: 164
            y: 0
            width: 82
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle {
              id: actScanIcon
              x: 29
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "background"

              Rectangle {
                x: 6
                y: 6
                width: 12
                height: 12
                radius: 2
                color: "#00000000"
                border.width: 1
                border.color: "accent"
              }

              Rectangle {
                x: 9
                y: 11
                width: 6
                height: 2
                color: "accent"
              }
            }

            Text {
              id: actScanLabel
              x: 0
              y: 46
              width: 82
              height: 16
              text: "Scan"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
            }
          }

          Rectangle {
            id: actMore
            x: 246
            y: 0
            width: 82
            height: 88
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Rectangle {
              id: actMoreIcon
              x: 29
              y: 14
              width: 24
              height: 24
              radius: 8
              color: "background"

              Text {
                x: 0
                y: 0
                width: 24
                height: 24
                text: "..."
                font.pixelSize: 12
                font.weight: 700
                color: "accent"
                horizontalAlignment: "center"
                verticalAlignment: "center"
              }
            }

            Text {
              id: actMoreLabel
              x: 0
              y: 46
              width: 82
              height: 16
              text: "More"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
            }
          }
        }

        Rectangle {
          id: insightCard
          x: 16
          y: 304
          width: 328
          height: 110
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 220
            height: 18
            text: "This week"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          Text {
            id: insightValue
            x: 16
            y: 32
            width: 180
            height: 20
            text: "$1,284 spent · 64% of budget"
            font.pixelSize: 10
            font.weight: 400
            color: "secondary"
          }

          Rectangle {
            id: bar1
            x: 16
            y: 64
            width: 24
            height: 26
            radius: 5
            color: "accent"
          }

          Rectangle {
            id: bar2
            x: 48
            y: 54
            width: 24
            height: 36
            radius: 5
            color: "accent"
          }

          Rectangle {
            id: bar3
            x: 80
            y: 42
            width: 24
            height: 48
            radius: 5
            color: "accent"
          }

          Rectangle {
            id: bar4
            x: 112
            y: 58
            width: 24
            height: 32
            radius: 5
            color: "accent"
          }

          Rectangle {
            id: bar5
            x: 144
            y: 70
            width: 24
            height: 20
            radius: 5
            color: "border"
          }

          Text {
            x: 186
            y: 58
            width: 128
            height: 32
            text: "You are on track for this month."
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
            wrapMode: "word"
          }
        }

        Text {
          id: recentTitle
          x: 18
          y: 430
          width: 200
          height: 22
          text: "Recent activity"
          font.pixelSize: 13
          font.weight: 600
          color: "text"
        }

        Rectangle {
          id: seeAllBox
          x: 272
          y: 430
          width: 72
          height: 22
          color: "#00000000"
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 72
            height: 22
            text: "See all"
            font.pixelSize: 10
            font.weight: 600
            color: "accent"
            horizontalAlignment: "right"
            verticalAlignment: "center"
          }
        }

        Rectangle {
          id: activityCard
          x: 16
          y: 462
          width: 328
          height: 204
          radius: 16
          color: "surface"
          shadow: "card"

          ListItem {
            id: homeRow1
            x: 0
            y: 0
            width: 328
            height: 68
            text: "Apple Inc."
            secondary: "Buy 2 · +$420"
            leading: "arrow_down"
          }

          ListItem {
            id: homeRow2
            x: 0
            y: 68
            width: 328
            height: 68
            text: "Tesla"
            secondary: "Sell 1 · +$86"
            leading: "arrow_up"
          }

          ListItem {
            id: homeRow3
            x: 0
            y: 136
            width: 328
            height: 68
            text: "Shoprite"
            secondary: "Dividend · +$18"
            leading: "clock"
          }
        }

        Rectangle {
          id: promo
          x: 16
          y: 686
          width: 328
          height: 120
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 14
            width: 240
            height: 18
            text: "Learn while you trade"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          Text {
            id: promoBody
            x: 16
            y: 38
            width: 280
            height: 36
            text: "Five-minute lessons on risk, orders and reading a balance sheet."
            font.pixelSize: 10
            font.weight: 400
            color: "secondary"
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
            color: "background"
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
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }
      }
    }

    // ══ Explore ═════════════════════════════════════════════════════════
    ScrollView {
      id: explorePage
      x: 0
      y: 56
      width: 360
      height: 520
      frameless: true
      contentWidth: 360
      contentHeight: 720
      visible: false

      Rectangle {
        id: exploreContent
        width: 360
        height: 720
        color: "background"

        Rectangle {
          id: searchBox
          x: 16
          y: 12
          width: 328
          height: 44
          radius: 14
          color: "surface"
          border.width: 1
          border.color: "border"
          clickable: true
          cursor: "pointing"

          Text {
            x: 16
            y: 0
            width: 280
            height: 44
            text: "Search stocks, ETFs and crypto"
            font.pixelSize: 11
            font.weight: 400
            color: "secondary"
            verticalAlignment: "center"
          }
        }

        // Android filter chips.
        Rectangle {
          id: chipAll
          x: 16
          y: 68
          width: 62
          height: 34
          radius: 17
          color: "accent"
          selected: true
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 62
            height: 34
            text: "All"
            font.pixelSize: 10
            font.weight: 600
            color: "#FFFFFF"
            horizontalAlignment: "center"
            verticalAlignment: "center"
          }
        }

        Rectangle {
          id: chipStocks
          x: 86
          y: 68
          width: 82
          height: 34
          radius: 17
          color: "surface"
          border.width: 1
          border.color: "border"
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 82
            height: 34
            text: "Stocks"
            font.pixelSize: 10
            font.weight: 500
            color: "secondary"
            horizontalAlignment: "center"
            verticalAlignment: "center"
          }
        }

        Rectangle {
          id: chipCrypto
          x: 176
          y: 68
          width: 82
          height: 34
          radius: 17
          color: "surface"
          border.width: 1
          border.color: "border"
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 82
            height: 34
            text: "Crypto"
            font.pixelSize: 10
            font.weight: 500
            color: "secondary"
            horizontalAlignment: "center"
            verticalAlignment: "center"
          }
        }

        // iOS segmented control.
        Rectangle {
          id: segTrack
          x: 16
          y: 68
          width: 328
          height: 36
          radius: 10
          color: "surface"
          border.width: 1
          border.color: "border"
          visible: false

          Rectangle {
            id: segStocks
            x: 3
            y: 3
            width: 106
            height: 30
            radius: 8
            color: "accent"
            selected: true
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 106
              height: 30
              text: "Stocks"
              font.pixelSize: 10
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: segCrypto
            x: 111
            y: 3
            width: 106
            height: 30
            radius: 8
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 106
              height: 30
              text: "Crypto"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: segETFs
            x: 219
            y: 3
            width: 106
            height: 30
            radius: 8
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 106
              height: 30
              text: "ETFs"
              font.pixelSize: 10
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }

        Text {
          id: watchTitle
          x: 18
          y: 122
          width: 220
          height: 22
          text: "Watchlist"
          font.pixelSize: 13
          font.weight: 600
          color: "text"
        }

        Rectangle {
          id: watchCard
          x: 16
          y: 150
          width: 328
          height: 256
          radius: 16
          color: "surface"
          shadow: "card"

          ListItem {
            id: watch1
            x: 0
            y: 0
            width: 328
            height: 64
            text: "Apple Inc."
            secondary: "AAPL · $228.40 · +1.2%"
            leading: "grid"
            trailing: "chevron"
          }

          ListItem {
            id: watch2
            x: 0
            y: 64
            width: 328
            height: 64
            text: "Nvidia"
            secondary: "NVDA · $138.12 · +2.8%"
            leading: "grid"
            trailing: "chevron"
          }

          ListItem {
            id: watch3
            x: 0
            y: 128
            width: 328
            height: 64
            text: "Bitcoin"
            secondary: "BTC · $94,210 · -0.6%"
            leading: "grid"
            trailing: "chevron"
          }

          ListItem {
            id: watch4
            x: 0
            y: 192
            width: 328
            height: 64
            text: "S&P 500 ETF"
            secondary: "SPY · $604.18 · +0.4%"
            leading: "document"
            trailing: "chevron"
          }
        }

        Text {
          id: moversTitle
          x: 18
          y: 424
          width: 220
          height: 22
          text: "Top movers"
          font.pixelSize: 13
          font.weight: 600
          color: "text"
        }

        Rectangle {
          id: moversCard
          x: 16
          y: 452
          width: 328
          height: 180
          radius: 16
          color: "surface"
          shadow: "card"

          ListItem {
            id: mover1
            x: 0
            y: 0
            width: 328
            height: 60
            text: "Shoprite"
            secondary: "SHP · +4.8% today"
            leading: "arrow_up"
          }

          ListItem {
            id: mover2
            x: 0
            y: 60
            width: 328
            height: 60
            text: "MTN"
            secondary: "MTN · +3.1% today"
            leading: "arrow_up"
          }

          ListItem {
            id: mover3
            x: 0
            y: 120
            width: 328
            height: 60
            text: "Sasol"
            secondary: "SOL · -1.9% today"
            leading: "arrow_down"
          }
        }

        Rectangle {
          id: alertBtn
          x: 16
          y: 648
          width: 328
          height: 44
          radius: 12
          color: "accent"
          clickable: true
          cursor: "pointing"

          Text {
            x: 0
            y: 0
            width: 328
            height: 44
            text: "Create a price alert"
            font.pixelSize: 11
            font.weight: 600
            color: "#FFFFFF"
            horizontalAlignment: "center"
            verticalAlignment: "center"
          }
        }
      }
    }

    // ══ You ═════════════════════════════════════════════════════════════
    ScrollView {
      id: youPage
      x: 0
      y: 56
      width: 360
      height: 520
      frameless: true
      contentWidth: 360
      contentHeight: 780
      visible: false

      Rectangle {
        id: youContent
        width: 360
        height: 780
        color: "background"

        Rectangle {
          id: profileCard
          x: 16
          y: 12
          width: 328
          height: 96
          radius: 16
          color: "surface"
          shadow: "card"

          Rectangle {
            id: avatar
            x: 16
            y: 20
            width: 56
            height: 56
            radius: 28
            color: "accent"

            Text {
              x: 0
              y: 0
              width: 56
              height: 56
              text: "S"
              font.pixelSize: 20
              font.weight: 700
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Text {
            id: profileName
            x: 84
            y: 24
            width: 220
            height: 22
            text: "Siya Dlamini"
            font.pixelSize: 14
            font.weight: 600
            color: "text"
          }

          Text {
            id: profileEmail
            x: 84
            y: 48
            width: 220
            height: 18
            text: "siya@example.com · Pro"
            font.pixelSize: 10
            font.weight: 400
            color: "secondary"
          }
        }

        Rectangle {
          id: settingsCard
          x: 16
          y: 124
          width: 328
          height: 168
          radius: 16
          color: "surface"
          shadow: "card"

          ListItem {
            id: setAccount
            x: 0
            y: 0
            width: 328
            height: 56
            text: "Account"
            leading: "user"
            trailing: "chevron"
          }

          ListItem {
            id: setSecurity
            x: 0
            y: 56
            width: 328
            height: 56
            text: "Security"
            leading: "document"
            trailing: "chevron"
          }

          ListItem {
            id: setNotifs
            x: 0
            y: 112
            width: 328
            height: 56
            text: "Notifications"
            leading: "clock"
            trailing: "chevron"
          }
        }

        Rectangle {
          id: prefsCard
          x: 16
          y: 308
          width: 328
          height: 270
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 200
            height: 18
            text: "Preferences"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          TextField {
            id: nameField
            x: 16
            y: 36
            width: 296
            height: 36
            text: "Siya Dlamini"
            placeholderText: "Display name"
          }

          Text {
            x: 16
            y: 86
            width: 220
            height: 18
            text: "Face ID"
            font.pixelSize: 11
            font.weight: 500
            color: "text"
          }

          Switch {
            id: switchBio
            x: 256
            y: 84
            width: 56
            height: 28
            checked: true
          }

          Text {
            x: 16
            y: 122
            width: 220
            height: 18
            text: "Price alerts"
            font.pixelSize: 11
            font.weight: 500
            color: "text"
          }

          Switch {
            id: switchAlerts
            x: 256
            y: 120
            width: 56
            height: 28
            checked: true
          }

          Text {
            x: 16
            y: 158
            width: 220
            height: 18
            text: "Risk level"
            font.pixelSize: 11
            font.weight: 500
            color: "text"
          }

          Slider {
            id: sliderRisk
            x: 16
            y: 182
            width: 296
            height: 28
            value: 65
          }

          Text {
            x: 16
            y: 216
            width: 220
            height: 18
            text: "Profile completion"
            font.pixelSize: 11
            font.weight: 500
            color: "text"
          }

          ProgressBar {
            id: progressProfile
            x: 16
            y: 240
            width: 296
            height: 12
            value: 80
          }
        }

        Button {
          id: signOutBtn
          x: 16
          y: 596
          width: 328
          height: 44
          text: "Sign out"
        }

        Button {
          id: deleteBtn
          x: 16
          y: 652
          width: 328
          height: 44
          text: "Delete account"
        }

        Text {
          x: 16
          y: 712
          width: 328
          height: 40
          text: "MeUI phone · 1.0.0 · MIT"
          font.pixelSize: 9
          font.weight: 400
          color: "secondary"
          horizontalAlignment: "center"
        }
      }
    }


    // ══ Kit ═════════════════════════════════════════════════════════════
    ScrollView {
      id: kitPage
      x: 0
      y: 56
      width: 360
      height: 520
      frameless: true
      contentWidth: 360
      contentHeight: 1364
      visible: false

      Rectangle {
        id: kitContent
        width: 360
        height: 1364
        color: "background"

        Rectangle {
          id: kitActions
          x: 16
          y: 12
          width: 328
          height: 236
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 220
            height: 18
            text: "Actions"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          Rectangle {
            id: kitSheetBtn
            x: 16
            y: 38
            width: 140
            height: 40
            radius: 20
            color: "accent"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitSheetLabel
              x: 0
              y: 0
              width: 140
              height: 40
              text: "Bottom sheet"
              font.pixelSize: 10
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitAlertBtn
            x: 164
            y: 38
            width: 148
            height: 40
            radius: 20
            color: "background"
            border.width: 1
            border.color: "accent"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitAlertLabel
              x: 0
              y: 0
              width: 148
              height: 40
              text: "Alert"
              font.pixelSize: 10
              font.weight: 600
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitActionBtn
            x: 16
            y: 86
            width: 140
            height: 40
            radius: 20
            color: "background"
            border.width: 1
            border.color: "border"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitActionLabel
              x: 0
              y: 0
              width: 140
              height: 40
              text: "Action sheet"
              font.pixelSize: 10
              font.weight: 600
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitSearchBtn
            x: 164
            y: 86
            width: 148
            height: 40
            radius: 20
            color: "#00000000"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitSearchLabel
              x: 0
              y: 0
              width: 148
              height: 40
              text: "Search"
              font.pixelSize: 10
              font.weight: 600
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitToastBtn
            x: 16
            y: 134
            width: 296
            height: 40
            radius: 20
            color: "background"
            border.width: 1
            border.color: "border"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitToastLabel
              x: 0
              y: 0
              width: 296
              height: 40
              text: "Show snackbar"
              font.pixelSize: 10
              font.weight: 600
              color: "accent"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitChip1
            x: 16
            y: 190
            width: 84
            height: 30
            radius: 15
            color: "accent"
            selected: true
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 84
              height: 30
              text: "Filter"
              font.pixelSize: 9
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitChip2
            x: 108
            y: 190
            width: 84
            height: 30
            radius: 15
            color: "background"
            border.width: 1
            border.color: "border"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 84
              height: 30
              text: "Nearby"
              font.pixelSize: 9
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }

          Rectangle {
            id: kitChip3
            x: 200
            y: 190
            width: 84
            height: 30
            radius: 15
            color: "background"
            border.width: 1
            border.color: "border"
            clickable: true
            cursor: "pointing"

            Text {
              x: 0
              y: 0
              width: 84
              height: 30
              text: "Saved"
              font.pixelSize: 9
              font.weight: 500
              color: "secondary"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }

        Rectangle {
          id: kitSelection
          x: 16
          y: 260
          width: 328
          height: 230
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 220
            height: 18
            text: "Selection"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          CheckBox {
            id: kitCheck1
            x: 16
            y: 38
            width: 296
            height: 28
            text: "Push notifications"
            checked: true
          }

          CheckBox {
            id: kitCheck2
            x: 16
            y: 72
            width: 296
            height: 28
            text: "Weekly summary"
          }

          RadioButton {
            id: kitRadio1
            x: 16
            y: 110
            width: 140
            height: 28
            text: "Balanced"
            groupID: "risk"
            checked: true
          }

          RadioButton {
            id: kitRadio2
            x: 166
            y: 110
            width: 150
            height: 28
            text: "Growth"
            groupID: "risk"
          }

          Text {
            x: 16
            y: 154
            width: 200
            height: 18
            text: "Face ID"
            font.pixelSize: 11
            font.weight: 500
            color: "text"
          }

          Switch {
            id: kitSwitch
            x: 256
            y: 148
            width: 56
            height: 28
            checked: true
          }

          Text {
            x: 16
            y: 184
            width: 280
            height: 16
            text: "Unlock with biometrics"
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
          }
        }

        Rectangle {
          id: kitInputs
          x: 16
          y: 514
          width: 328
          height: 240
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 220
            height: 18
            text: "Inputs"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          TextField {
            id: kitField
            x: 16
            y: 38
            width: 296
            height: 40
            placeholderText: "Search or enter a value"
          }

          ComboBox {
            id: kitCombo
            x: 16
            y: 90
            width: 296
            height: 36
            currentIndex: 0
            model: ["USD", "EUR", "ZAR"]
          }

          Slider {
            id: kitSlider
            x: 16
            y: 140
            width: 296
            height: 28
            value: 60
          }

          ProgressBar {
            id: kitProgress
            x: 16
            y: 180
            width: 296
            height: 12
            value: 72
          }

          Text {
            id: kitInputNote
            x: 16
            y: 202
            width: 296
            height: 16
            text: "$1,800 of $2,500 monthly budget"
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
          }
        }

        Rectangle {
          id: kitGestures
          x: 16
          y: 778
          width: 328
          height: 330
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 260
            height: 18
            text: "Lists & gestures"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          SwipeActionRow {
            id: kitSwipe
            x: 16
            y: 40
            width: 296
            height: 64

            ListItem {
              id: kitSwipeRow
              x: 0
              y: 0
              width: 296
              height: 64
              text: "Swipe for actions"
              secondary: "archive or delete"
              leading: "document"
            }
          }

          PullToRefresh {
            id: kitPull
            x: 16
            y: 116
            width: 296
            height: 170

            Rectangle {
              id: kitPullContent
              x: 0
              y: 0
              width: 296
              height: 170
              color: "surface"

              ListItem {
                id: kitPull1
                x: 0
                y: 0
                width: 296
                height: 56
                text: "Pull to refresh"
                secondary: "drag this list down"
                leading: "clock"
              }

              ListItem {
                id: kitPull2
                x: 0
                y: 56
                width: 296
                height: 56
                text: "Second row"
                secondary: "the wrapper reports the gesture"
                leading: "document"
              }

              ListItem {
                id: kitPull3
                x: 0
                y: 112
                width: 296
                height: 56
                text: "Third row"
                secondary: "the app calls Done()"
                leading: "folder"
              }
            }
          }

          Text {
            x: 16
            y: 296
            width: 296
            height: 16
            text: "Swipe left on the row; pull down on the list."
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
          }
        }

        Rectangle {
          id: kitBanner
          x: 16
          y: 1132
          width: 328
          height: 96
          radius: 16
          color: "surface"
          shadow: "card"

          Rectangle {
            x: 0
            y: 0
            width: 4
            height: 96
            radius: 2
            color: "accent"
          }

          Text {
            x: 16
            y: 12
            width: 200
            height: 18
            text: "Market update"
            font.pixelSize: 11
            font.weight: 600
            color: "text"
          }

          Text {
            id: kitBannerBody
            x: 16
            y: 34
            width: 200
            height: 36
            text: "AAPL is up 2.4% after the open; your alert is close."
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
            wrapMode: "word"
          }

          Rectangle {
            id: kitBannerBtn
            x: 228
            y: 30
            width: 84
            height: 36
            radius: 18
            color: "accent"
            clickable: true
            cursor: "pointing"

            Text {
              id: kitBannerLabel
              x: 0
              y: 0
              width: 84
              height: 36
              text: "View"
              font.pixelSize: 10
              font.weight: 600
              color: "#FFFFFF"
              horizontalAlignment: "center"
              verticalAlignment: "center"
            }
          }
        }

        Rectangle {
          id: kitSwatches
          x: 16
          y: 1244
          width: 328
          height: 100
          radius: 16
          color: "surface"
          shadow: "card"

          Text {
            x: 16
            y: 12
            width: 220
            height: 18
            text: "Theme tokens"
            font.pixelSize: 12
            font.weight: 600
            color: "text"
          }

          Rectangle {
            id: swatchAccent
            x: 16
            y: 38
            width: 52
            height: 28
            radius: 8
            color: "accent"
            clickable: true
          }

          Rectangle {
            id: swatchSuccess
            x: 76
            y: 38
            width: 52
            height: 28
            radius: 8
            color: "success"
          }

          Rectangle {
            id: swatchWarning
            x: 136
            y: 38
            width: 52
            height: 28
            radius: 8
            color: "warning"
          }

          Rectangle {
            id: swatchError
            x: 196
            y: 38
            width: 52
            height: 28
            radius: 8
            color: "error"
          }

          Rectangle {
            id: swatchBorder
            x: 256
            y: 38
            width: 52
            height: 28
            radius: 8
            color: "border"
          }

          Text {
            x: 16
            y: 74
            width: 296
            height: 16
            text: "accent · success · warning · error · border"
            font.pixelSize: 9
            font.weight: 400
            color: "secondary"
          }
        }
      }
    }

    NavigationRail {
      id: rail
      x: 0
      y: 56
      width: 80
      height: 520
      visible: false
    }

    NavigationBar {
      id: nav
      x: 0
      y: 576
      width: 360
      height: 64
    }

    Rectangle {
      id: fab
      x: 288
      y: 504
      width: 56
      height: 56
      radius: 18
      color: "accent"
      shadow: "card"
      clickable: true
      cursor: "pointing"
      visible: false

      Text {
        x: 0
        y: 0
        width: 56
        height: 56
        text: "+"
        font.pixelSize: 24
        font.weight: 500
        color: "#FFFFFF"
        horizontalAlignment: "center"
        verticalAlignment: "center"
      }
    }

    Rectangle {
      id: homeIndicator
      x: 113
      y: 626
      width: 134
      height: 5
      radius: 3
      color: "text"
      opacity: 0.7
      visible: false
    }

    Snackbar {
      id: snack
      x: 16
      y: 496
      width: 328
      height: 48
    }
  }
}
