go mod init example.com/hello
This file tells the go tools essential information about your code. If you planned to distribute your application, you would include where the code was available for download as well as information about dependencies. The name of the module, example.com/hello, usually refers to a URL where the module can be found and downloaded. For compatibility with tools we'll start using soon, make sure your module's name has a dot somewhere in it, like the dot in .com of example.com/hello. For now, your module file is minimal, and you can leave it that way. To read more about modules, you can check out the reference in the Golang documentation. We can get back to testing and learning Go now since the tests should run, even on Go 1.16.

In future chapters, you will need to run go mod init SOMENAME in each new folder before running commands like go test or go build.

It's worth being clear that SOMENAME, the module's name, is unrelated to package main (which every .go file in this book so far declares at the top). The module name is just an identifier for your project as a whole - it doesn't need to be called main, and go run, go test and go build will all work correctly with whatever name you choose, run from inside that same folder.




 go test -bench="." -benchmem
 goos: windows
goarch: amd64
pkg: example.com/wcv1
cpu: Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz
BenchmarkRepeat-12       2221135               538.4 ns/op           400 B/op          3 allocs/o

400 B/op - the number of bytes allocated per iteration
3 allocs/o - the number of memory allocations per iteration