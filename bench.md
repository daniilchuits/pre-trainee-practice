goos: windows
goarch: amd64
pkg: github.com/daniilchuits/pre-trainee-practice/internal/wordcount
cpu: 13th Gen Intel(R) Core(TM) i7-1355U
BenchmarkTokens-12    	     1713	   703042 ns/op	        540200 B/op	       12581 allocs/op
BenchmarkCount-12            12436	   96065 ns/op	        1384 B/op	       5 allocs/op
BenchmarkJoinPlus-12         1	       17463534500 ns/op	74240417384 B/op   205217 allocs/op
BenchmarkJoinBuilder-12    	 435	   2579157 ns/op	    4127513 B/op	   32 allocs/op