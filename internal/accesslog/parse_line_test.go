package accesslog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	okString = "203.0.113.10 GET /api/books 200 142"
	okLine   = Line{
		IP:     "203.0.113.10",
		Method: "GET",
		Path:   "/api/books",
		Status: 200,
		Bytes:  142,
	}
)

func TestParseLine(t *testing.T) {

	testCases := []struct {
		name    string
		str     string
		expLine Line
		expBool bool
	}{
		{
			"empty line", "", Line{}, false,
		},
		{
			"empty line after trim", "     ", Line{}, false,
		},
		{
			"comment line", "#", Line{}, false,
		},
		{
			"comment line spaces", "    #", Line{}, false,
		},
		{
			"less than 5 parts", "203.0.113.10", Line{}, false,
		},
		{
			"more than 5 parts", "203.0.113.10 GET /api/books 200 142 zxc", Line{}, false,
		},
		{
			"non ATOI'ble status", "203.0.113.10 GET /api/books 200a", Line{}, false,
		},
		{
			"non ATOI'ble bytes", "203.0.113.10 GET /api/books 200 142bytes", Line{}, false,
		},
		{
			"wrong path", "203.0.113.10 GET api/books 200 142", Line{}, false,
		},
		{
			"tabulations", "203.0.113.10\tGET\t/api/books\t200\t142", okLine, true,
		},
		{
			"negative status", "203.0.113.10 GET /api/books -200 142", Line{}, false,
		},
		{
			"negative bytes", "203.0.113.10 GET /api/books 200 -142", Line{}, false,
		},
		{
			"non ATOI'ble status", "203.0.113.10 GET /api/books 200ok 142", Line{}, false,
		},
		{
			"ok line", okString, okLine, true,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			line, ok := ParseLine(tt.str)
			require.Equal(t, tt.expBool, ok)
			require.Equal(t, tt.expLine, line)
		})
	}

}
