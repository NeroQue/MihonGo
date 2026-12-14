module snippetcheck

go 1.23

require (
	example.com/yomu v0.0.0
	golang.org/x/image v0.18.0 // indirect
)

replace example.com/yomu => ./example.com/yomu
