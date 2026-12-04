module github.com/gravitton/hexagon/docs/images/generator

go 1.27

require (
	github.com/gravitton/geometry v1.24.0
	github.com/gravitton/grid v1.7.0
	github.com/gravitton/hexagon v1.9.2
)

require github.com/gravitton/container v1.1.1 // indirect

replace github.com/gravitton/hexagon => ../../..
