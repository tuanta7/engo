package lightspeed

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/vmihailenco/msgpack/v5"
)

type TypesSuite struct {
	suite.Suite
}

func TestTypesSuite(t *testing.T) {
	suite.Run(t, new(TypesSuite))
}

func (s *TypesSuite) TestTimestampJSON() {
	tests := []struct {
		name string
		in   string
		want time.Time
	}{
		{"seconds and nanos", `{"Seconds":1779762571,"Nanos":101000000}`, time.Unix(1779762571, 101000000)},
		{"unix seconds", `1757992500`, time.Unix(1757992500, 0)},
		{"unix millis", `1757992500123`, time.UnixMilli(1757992500123)},
		{"rfc3339", `"2026-01-19T07:45:23.5Z"`, time.Date(2026, 1, 19, 7, 45, 23, 5e8, time.UTC)},
		{"null", `null`, time.Time{}},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			var ts Timestamp
			s.Require().NoError(json.Unmarshal([]byte(tt.in), &ts))
			s.True(ts.Equal(tt.want), "got %s, want %s", ts.Time, tt.want)
		})
	}
}

func (s *TypesSuite) TestTimestampInvalid() {
	var ts Timestamp
	s.Error(json.Unmarshal([]byte(`"not a time"`), &ts))
	s.Error(json.Unmarshal([]byte(`true`), &ts))
}

func (s *TypesSuite) TestTimestampMsgpack() {
	data, err := msgpack.Marshal(map[string]any{"Seconds": 1779762571, "Nanos": 101000000})
	s.Require().NoError(err)

	var ts Timestamp
	s.Require().NoError(msgpack.Unmarshal(data, &ts))
	s.True(ts.Equal(time.Unix(1779762571, 101000000)), "got %s", ts.Time)
}

func (s *TypesSuite) TestInt64JSON() {
	tests := map[string]Int64{
		`1398200`: 1398200,
		`"12"`:    12,
		`494e3`:   494000,
		`null`:    0,
	}
	for in, want := range tests {
		s.Run(in, func() {
			var n Int64
			s.Require().NoError(json.Unmarshal([]byte(in), &n))
			s.Equal(want, n)
		})
	}
}

func (s *TypesSuite) TestInt64Msgpack() {
	for _, in := range []any{"12", 12, 12.0} {
		data, err := msgpack.Marshal(in)
		s.Require().NoError(err)

		var n Int64
		s.Require().NoError(msgpack.Unmarshal(data, &n))
		s.Equal(Int64(12), n, "input %#v", in)
	}
}

func (s *TypesSuite) TestParseResolution() {
	for _, r := range Resolutions {
		got, err := ParseResolution(string(r))
		s.NoError(err)
		s.Equal(r, got)
	}
	for _, bad := range []string{"", "2", "1h", "1M"} {
		_, err := ParseResolution(bad)
		s.Error(err, "ParseResolution(%q)", bad)
	}
}

func (s *TypesSuite) TestOHLCTimes() {
	o := OHLC{Time: 1757992500, Resolution: Resolution15Minutes}
	s.Equal(time.Unix(1757992500, 0).UTC(), o.OpenTime())
	s.Equal(o.OpenTime().Add(15*time.Minute), o.CloseTime())
}
