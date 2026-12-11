package rss_test

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding/unicode"

	"github.com/dsh2dsh/gofeed/v2/options"
	"github.com/dsh2dsh/gofeed/v2/rss"
)

func TestParse(t *testing.T) {
	data, err := os.ReadFile("testdata/bench/large_rss.xml")
	require.NoError(t, err)

	feed, err := rss.NewParser().Parse(bytes.NewReader(data))
	require.NoError(t, err)
	assert.NotNil(t, feed)
}

func BenchmarkParse(b *testing.B) {
	data, err := os.ReadFile("testdata/bench/large_rss.xml")
	require.NoError(b, err)

	var bytesReader bytes.Reader

	b.ReportAllocs()
	for b.Loop() {
		var parser rss.Parser
		bytesReader.Reset(data)
		parser.Parse(&bytesReader, options.WithStrictChars(true))
	}
}

func TestParser_Parse(t *testing.T) {
	processTestFiles(t, "testdata", nil)
}

func processTestFiles(t *testing.T, dirPath string,
	parserFunc func(r io.Reader) (*rss.Feed, error),
) {
	files, _ := filepath.Glob(path.Join(dirPath, "*.xml"))
	for _, f := range files {
		base := filepath.Base(f)
		name := strings.TrimSuffix(base, filepath.Ext(base))

		t.Run(name, func(t *testing.T) {
			t.Logf("Testing %s ... ", base)

			// Get json encoded expected feed result
			e, err := os.ReadFile(path.Join(dirPath, name) + ".json")
			require.NoError(t, err)

			// Unmarshal expected feed
			var expected struct {
				rss.Feed

				ErrorContains string `json:"errorContains"`
			}
			require.NoError(t, json.Unmarshal(e, &expected))

			// Get actual source feed
			f, err := os.ReadFile(path.Join(dirPath, name) + ".xml")
			require.NoError(t, err)

			// Parse actual feed
			if parserFunc == nil {
				parserFunc = func(r io.Reader) (*rss.Feed, error) {
					return rss.NewParser().Parse(r)
				}
			}
			actual, err := parserFunc(bytes.NewReader(f))

			if expected.ErrorContains != "" {
				t.Log(err)
				require.ErrorContains(t, err, expected.ErrorContains)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, &expected.Feed, actual,
				"Feed file %s.xml did not match expected output %s.json", name, name)
		})
	}
}

func TestParser_Parse_withSkipUnknownElements(t *testing.T) {
	processTestFiles(t, "testdata/skip_unknown_elements",
		func(r io.Reader) (*rss.Feed, error) {
			return rss.NewParser().Parse(r, options.WithSkipUnknownElements(true))
		})
}

func TestParser_Parse_utf16Encoding(t *testing.T) {
	document := `<?xml version="1.0" encoding="utf-16"?><rss version="2.0"><channel><title>Título</title><item><title>i</title></item></channel></rss>`

	tests := []struct {
		name string
		e    unicode.Endianness
		b    unicode.BOMPolicy
	}{
		{"utf16le BOM", unicode.LittleEndian, unicode.UseBOM},
		{"utf16be BOM", unicode.BigEndian, unicode.UseBOM},
		{"utf16le no BOM", unicode.LittleEndian, unicode.IgnoreBOM},
		{"utf16be no BOM", unicode.BigEndian, unicode.IgnoreBOM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := unicode.UTF16(tt.e, tt.b).
				NewEncoder().
				Bytes([]byte(document))
			require.NoError(t, err, "unable create UTF16 encoder")

			feed, err := rss.NewParser().Parse(bytes.NewReader(data))
			require.NoError(t, err)
			assert.Equal(t, "Título", feed.Title, "Incorrect feed title")
			assert.Len(t, feed.Items, 1, "Incorrect number of items")
		})
	}
}

func TestParser_Parse_utf8BOM(t *testing.T) {
	document := `<?xml version="1.0" encoding="utf-8"?><rss version="2.0"><channel><title>Título</title><item><title>i</title></item></channel></rss>`

	data, err := unicode.UTF8BOM.NewEncoder().Bytes([]byte(document))
	require.NoError(t, err, "unable create UTF-8 encoder")

	feed, err := rss.NewParser().Parse(bytes.NewReader(data))
	require.NoError(t, err)
	assert.Equal(t, "Título", feed.Title, "Incorrect feed title")
	assert.Len(t, feed.Items, 1, "Incorrect number of items")
}

// RSS 1.0/0.9 feeds that declare the RSS namespace on <channel> instead of
// <rdf:RDF> must still report Version "1.0" / "0.9" (issue #406).
func TestParser_Parse_RDFVersionOnChannel(t *testing.T) {
	for _, tc := range []struct {
		name string
		ns   string
		want string
	}{
		{"RSS 1.0", "http://purl.org/rss/1.0/", "1.0"},
		{"RSS 0.9", "http://my.netscape.com/rdf/simple/0.9/", "0.9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
				<channel xmlns="` + tc.ns + `" rdf:about="https://example.org/feed.rdf">
					<title>Example</title>
					<link>https://example.org/</link>
					<description>d</description>
				</channel>
				<item xmlns="` + tc.ns + `" rdf:about="https://example.org/1">
					<title>Item</title>
					<link>https://example.org/1</link>
				</item>
			</rdf:RDF>`

			f, err := rss.NewParser().Parse(strings.NewReader(data))
			require.NoError(t, err)

			assert.Equal(t, tc.want, f.Version)
			assert.Equal(t, "Example", f.Title)
			require.Len(t, f.Items, 1)
		})
	}
}

// <textInput><link> must resolve relative URLs against the in-scope xml:base
// (issue #404).
func TestParser_Parse_textInputXMLBase(t *testing.T) {
	data := `<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/" xml:base="https://example.org/media/">
		<channel>
			<title>Videos</title>
			<textInput>
				<title>Search</title>
				<description>Find</description>
				<name>q</name>
				<link>search</link>
			</textInput>
			<item>
				<title>Clip</title>
				<media:group>
					<media:content url="clip.mp4" type="video/mp4"/>
				</media:group>
			</item>
		</channel>
	</rss>`

	f, err := rss.NewParser().Parse(strings.NewReader(data))
	require.NoError(t, err)

	require.NotNil(t, f.TextInput)
	assert.Equal(t, "https://example.org/media/search", f.TextInput.Link)

	require.Len(t, f.Items, 1)
	item := f.Items[0]

	require.NotNil(t, item.Media)
	groups := item.Media.Groups

	require.Len(t, groups, 1)
	contents := groups[0].Contents

	require.Len(t, contents, 1)
	assert.Equal(t, "https://example.org/media/clip.mp4", contents[0].URL)
}
