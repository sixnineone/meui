module github.com/sixnineone/meui/tools/widgettester

go 1.25.0

require (
	github.com/sixnineone/meui v0.5.88
	github.com/sixnineone/meui-gl v0.5.22
	github.com/sixnineone/meui-widgets-charts v0.1.8
	github.com/sixnineone/meui-widgets-data v0.2.0
	github.com/sixnineone/meui-widgets-dev v0.1.9
	github.com/sixnineone/meui-widgets-rich v0.1.7
)

require (
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.1.0 // indirect
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
	github.com/llgcode/draw2d v0.0.0-20260213073409-1c39bbefe083 // indirect
	github.com/sixnineone/meui-render v0.2.7 // indirect
	github.com/sixnineone/meui-render-gl v0.3.20 // indirect
	github.com/sixnineone/meui-sdl v0.1.7 // indirect
	github.com/smacker/go-tree-sitter v0.0.0-20240827094217-dd81d9e9be82 // indirect
	golang.org/x/image v0.41.0 // indirect
)

replace github.com/sixnineone/meui => ../..

replace github.com/sixnineone/meui-gl => ../../../../../publish/meui-gl

replace github.com/sixnineone/meui-widgets-charts => ../../../../../publish/meui-widgets-charts

replace github.com/sixnineone/meui-widgets-data => ../../../../../publish/meui-widgets-data

replace github.com/sixnineone/meui-widgets-dev => ../../../../../publish/meui-widgets-dev

replace github.com/sixnineone/meui-widgets-rich => ../../../../../publish/meui-widgets-rich
