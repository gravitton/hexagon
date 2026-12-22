module github.com/gravitton/hexagon/docs/images/generator

go 1.27

require (
	github.com/gravitton/geometry v1.27.0
	github.com/gravitton/grid v1.9.0
	github.com/gravitton/hexagon v1.10.0
)

require github.com/gravitton/container v1.2.0 // indirect

replace github.com/gravitton/hexagon => ../../..
