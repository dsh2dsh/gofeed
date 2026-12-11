package gofeed_test

import (
	"bytes"
	jsonEnc "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dsh2dsh/gofeed/v2"
	"github.com/dsh2dsh/gofeed/v2/atom"
	"github.com/dsh2dsh/gofeed/v2/json"
	"github.com/dsh2dsh/gofeed/v2/rss"
)

func TestDefaultRSSTranslator_Translate(t *testing.T) {
	files, _ := filepath.Glob("testdata/translator/rss/*.xml")
	for _, f := range files {
		base := filepath.Base(f)
		name := strings.TrimSuffix(base, filepath.Ext(base))

		t.Run(name, func(t *testing.T) {
			t.Logf("Testing %s ... ", base)

			// Get json encoded expected feed result
			e, err := os.ReadFile(fmt.Sprintf("testdata/translator/rss/%s.json", name))
			require.NoError(t, err)

			// Unmarshal expected feed
			var expected struct {
				gofeed.Feed

				ErrorContains string `json:"errorContains"`
			}
			require.NoError(t, jsonEnc.Unmarshal(e, &expected))

			// Get actual source feed
			f, err := os.ReadFile(fmt.Sprintf("testdata/translator/rss/%s.xml", name))
			require.NoError(t, err)

			// Parse actual feed
			rssFeed, err := rss.NewParser().Parse(bytes.NewReader(f))
			require.NoError(t, err)

			var translator gofeed.DefaultRSSTranslator
			actual, err := translator.Translate(rssFeed, nil)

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

func TestDefaultRSSTranslator_Translate_WrongType(t *testing.T) {
	var translator gofeed.DefaultRSSTranslator
	af, err := translator.Translate("wrong type", nil)
	require.Nil(t, af)
	require.Error(t, err)
}

func TestDefaultAtomTranslator_Translate(t *testing.T) {
	files, _ := filepath.Glob("testdata/translator/atom/*.xml")
	for _, f := range files {
		base := filepath.Base(f)
		name := strings.TrimSuffix(base, filepath.Ext(base))

		t.Run(name, func(t *testing.T) {
			t.Logf("Testing %s ... ", base)

			// Get json encoded expected feed result
			e, err := os.ReadFile(fmt.Sprintf("testdata/translator/atom/%s.json", name))
			require.NoError(t, err)

			// Unmarshal expected feed
			var expected struct {
				gofeed.Feed

				ErrorContains string `json:"errorContains"`
			}
			require.NoError(t, jsonEnc.Unmarshal(e, &expected))

			// Get actual source feed
			f, err := os.ReadFile(fmt.Sprintf("testdata/translator/atom/%s.xml", name))
			require.NoError(t, err)

			// Parse actual feed
			atomFeed, err := atom.NewParser().Parse(bytes.NewReader(f))
			require.NoError(t, err)

			var translator gofeed.DefaultAtomTranslator
			actual, err := translator.Translate(atomFeed, nil)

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

func TestDefaultAtomTranslator_Translate_WrongType(t *testing.T) {
	translator := &gofeed.DefaultAtomTranslator{}
	af, err := translator.Translate("wrong type", nil)
	assert.Nil(t, af)
	assert.Error(t, err)
}

func TestDefaultJSONTranslator_Translate(t *testing.T) {
	files, _ := filepath.Glob("testdata/translator/json/*.json")
	for _, f := range files {
		base := filepath.Base(f)
		name := strings.TrimSuffix(base, filepath.Ext(base))

		if strings.HasSuffix(name, "expected") {
			continue
		}

		t.Run(name, func(t *testing.T) {
			t.Logf("Testing %s... ", name)

			// Get actual source feed
			f, err := os.ReadFile(
				fmt.Sprintf("testdata/translator/json/%s.json", name))
			require.NoError(t, err)

			// Parse actual feed
			fp := json.NewParser()
			jsonFeed, err := fp.Parse(bytes.NewReader(f))
			require.NoError(t, err)

			var translator gofeed.DefaultJSONTranslator
			actual, err := translator.Translate(jsonFeed, nil)
			require.NoError(t, err)

			// Get json encoded expected feed result
			e, err := os.ReadFile(
				fmt.Sprintf("testdata/translator/json/%s_expected.json", name))
			require.NoError(t, err)

			// Unmarshal expected feed
			var expected gofeed.Feed
			require.NoError(t, jsonEnc.Unmarshal(e, &expected),
				"unmarshal expected json")
			assert.Equal(t, &expected, actual)
		})
	}
}

/*

func TestDefaultJSONTranslator_Translate(t *testing.T) {
	name := "sample"
	fmt.Printf("Testing %s... ", name)

	// Get actual source feed
	ff := fmt.Sprintf("testdata/translator/json/%s.json", name)
	fmt.Println(ff)
	f, _ := ioutil.ReadFile(ff)

	// Parse actual feed
	translator := &gofeed.DefaultJSONTranslator{}
	fp := json.NewParser()
	feed, _ := fp.Parse(bytes.NewReader(f), nil)
	actual, _ := translator.Translate(feed, nil)

	assert.Equal(t, "title", actual.Title)
	assert.Equal(t, "description", actual.Description)
	assert.Equal(t, "https://sample-json-feed.com", actual.Link)
	assert.Equal(t, "https://sample-json-feed.com/feed.json", actual.FeedLink)
	assert.Equal(t, "2019-10-12T07:20:50.52Z", actual.Updated)
	assert.Equal(t, "2019-10-12T07:20:50Z", actual.UpdatedParsed.Format(time.RFC3339))
	assert.Equal(t, "2019-10-12T07:20:50.52Z", actual.Published)
	assert.Equal(t, "2019-10-12T07:20:50Z", actual.PublishedParsed.Format(time.RFC3339))
	assert.Equal(t, "author_name", actual.Author.Name)
	assert.Equal(t, "", actual.Author.Email)
	assert.Equal(t, "", actual.Language)
	assert.Equal(t, "https://sample-json-feed.com/icon.png", actual.Image.URL)
	assert.Equal(t, "", actual.Image.Title)
	assert.Equal(t, "", actual.Copyright)
	assert.Equal(t, "", actual.Generator)
	assert.Equal(t, 0, len(actual.Categories))
	assert.Equal(t, (*ext.DublinCoreExtension)(nil), actual.DublinCoreExt)
	assert.Equal(t, (*ext.ITunesFeedExtension)(nil), actual.ITunesExt)
	assert.Equal(t, ext.Extensions(nil), actual.Extensions)
	assert.Equal(t, "json", actual.FeedType)
	assert.Equal(t, "1.0", actual.FeedVersion)
	assert.Equal(t, "title", actual.Items[0].Title)
	assert.Equal(t, "summary", actual.Items[0].Description)
	assert.Equal(t, "<p>content_html</p>", actual.Items[0].Content)
	assert.Equal(t, "https://sample-json-feed.com/id", actual.Items[0].Link)
	assert.Equal(t, "2019-10-12T07:20:50.52Z", actual.Items[0].Updated)
	assert.Equal(t, "2019-10-12T07:20:50Z", actual.Items[0].UpdatedParsed.Format(time.RFC3339))
	assert.Equal(t, "2019-10-12T07:20:50.52Z", actual.Items[0].Published)
	assert.Equal(t, "2019-10-12T07:20:50Z", actual.Items[0].PublishedParsed.Format(time.RFC3339))
	assert.Equal(t, "author_name", actual.Items[0].Author.Name)
	assert.Equal(t, "", actual.Items[0].Author.Email)
	assert.Equal(t, "id", actual.Items[0].GUID)
	assert.Equal(t, "https://sample-json-feed.com/image.png", actual.Items[0].Image.URL)
	assert.Equal(t, "", actual.Items[0].Image.Title)
	assert.Equal(t, "tag1", actual.Items[0].Categories[0])
	assert.Equal(t, "tag2", actual.Items[0].Categories[1])
	assert.Equal(t, "https://sample-json-feed.com/attachment", (actual.Items[0].Enclosures)[0].URL)
	assert.Equal(t, "100", (actual.Items[0].Enclosures)[0].Length)
	assert.Equal(t, "audio/mpeg", (actual.Items[0].Enclosures)[0].Type)
	assert.Equal(t, (*ext.DublinCoreExtension)(nil), actual.Items[0].DublinCoreExt)
	assert.Equal(t, (*ext.ITunesItemExtension)(nil), actual.Items[0].ITunesExt)
	assert.Equal(t, ext.Extensions(nil), actual.Items[0].Extensions)

	name = "sample2"
	fmt.Printf("Testing %s... ", name)

	// Get actual source feed
	ff = fmt.Sprintf("testdata/translator/json/%s.json", name)
	fmt.Println(ff)
	f, _ = ioutil.ReadFile(ff)

	// Parse actual feed
	feed, _ = fp.Parse(bytes.NewReader(f), nil)
	actual, _ = translator.Translate(feed, nil)

	assert.Equal(t, "content_text", actual.Items[0].Content)
	assert.Equal(t, "https://sample-json-feed.com/banner_image.png", actual.Items[0].Image.URL)

}
*/

func TestDefaultJSONTranslator_Translate_WrongType(t *testing.T) {
	translator := &gofeed.DefaultJSONTranslator{}
	af, err := translator.Translate("wrong type", nil)
	assert.Nil(t, af)
	assert.Error(t, err)
}

// DisableContentImageScan turns off the HTML-parsing fallback that finds a
// first <img> in feed and item content; explicit images are unaffected.
func TestDisableContentImageScan(t *testing.T) {
	feed := `<rss version="2.0"><channel>
		<description><![CDATA[<p><img src="http://example.org/feed.png"/></p>]]></description>
		<item><description><![CDATA[<img src="http://example.org/item.png">]]></description></item>
	</channel></rss>`

	rssFeed, err := rss.NewParser().Parse(strings.NewReader(feed))
	require.NoError(t, err)
	require.NotNil(t, rssFeed)

	var def gofeed.DefaultRSSTranslator
	out, err := def.Translate(rssFeed, nil)
	require.NoError(t, err)
	assert.Nil(t, out.Image)
	assert.Nil(t, out.Items[0].Image)
}

// JSON Feed items without their own authors inherit the feed's top-level
// authors (JSON Feed 1.1) or author (JSON Feed 1.0).
func TestJSONFeedItemAuthorFallback(t *testing.T) {
	translate := func(in string) *gofeed.Feed {
		var translator gofeed.DefaultJSONTranslator
		fp := json.NewParser()

		feed, err := fp.Parse(strings.NewReader(in), nil)
		require.NoError(t, err)
		require.NotNil(t, feed)

		translated, err := translator.Translate(feed, nil)
		require.NoError(t, err)
		require.NotNil(t, translated)
		return translated
	}

	t.Run("JSON Feed 1.1 top-level authors fallback", func(t *testing.T) {
		in := `{"version":"https://jsonfeed.org/version/1.1","title":"t",
 "authors":[{"name":"Ann","url":"https://example.com/ann"}],
 "items":[{"id":"1","content_text":"x","authors":[{"name":"Bob"}]},
          {"id":"2","content_text":"x"},
          {"id":"3","content_text":"x","authors":[]}]}`

		feed := translate(in)
		require.Len(t, feed.Authors, 1)
		assert.Equal(t, "Ann", feed.Authors[0].Name)

		require.Len(t, feed.Items, 3)

		// Item 1 specifies authors, should not inherit
		require.Len(t, feed.Items[0].Authors, 1)
		assert.Equal(t, "Bob", feed.Items[0].Authors[0].Name)

		// Item 2 specifies no authors, should inherit feed authors
		require.Len(t, feed.Items[1].Authors, 1)
		assert.Equal(t, "Ann", feed.Items[1].Authors[0].Name)
		assert.Equal(t, "https://example.com/ann", feed.Items[1].Authors[0].URL)

		// Item 3 explicitly specifies empty authors, should not inherit
		assert.Empty(t, feed.Items[2].Authors)
	})

	t.Run("JSON Feed 1.0 top-level author fallback", func(t *testing.T) {
		in := `{"version":"https://jsonfeed.org/version/1","title":"t",
 "author":{"name":"Ann","url":"https://example.com/ann"},
 "items":[{"id":"1","content_text":"x","author":{"name":"Bob"}},
          {"id":"2","content_text":"x"}]}`

		feed := translate(in)
		require.NotNil(t, feed.Author)
		assert.Equal(t, "Ann", feed.Author.Name)
		require.Len(t, feed.Authors, 1)
		assert.Equal(t, "Ann", feed.Authors[0].Name)

		require.Len(t, feed.Items, 2)

		// Item 1 specifies author, should not inherit
		require.NotNil(t, feed.Items[0].Author)
		assert.Equal(t, "Bob", feed.Items[0].Author.Name)
		require.Len(t, feed.Items[0].Authors, 1)
		assert.Equal(t, "Bob", feed.Items[0].Authors[0].Name)

		// Item 2 specifies no author, should inherit feed author
		require.NotNil(t, feed.Items[1].Author)
		assert.Equal(t, "Ann", feed.Items[1].Author.Name)
		assert.Equal(t, "https://example.com/ann", feed.Items[1].Author.URL)
		require.Len(t, feed.Items[1].Authors, 1)
		assert.Equal(t, "Ann", feed.Items[1].Authors[0].Name)
	})

	t.Run("Feed without authors leaves item authors nil", func(t *testing.T) {
		in := `{"version":"https://jsonfeed.org/version/1.1","title":"t",
 "items":[{"id":"1","content_text":"x"}]}`

		feed := translate(in)
		assert.Nil(t, feed.Author)
		assert.Nil(t, feed.Authors)

		require.Len(t, feed.Items, 1)
		assert.Nil(t, feed.Items[0].Author)
		assert.Nil(t, feed.Items[0].Authors)
	})

	t.Run("Multiple inherited authors are cloned per item", func(t *testing.T) {
		in := `{"version":"https://jsonfeed.org/version/1.1","title":"t",
 "authors":[{"name":"Ann"},{"name":"Ben"}],
 "items":[{"id":"1","content_text":"x"},{"id":"2","content_text":"x"}]}`

		feed := translate(in)
		require.Len(t, feed.Items[0].Authors, 2)
		assert.Equal(t, "Ann", feed.Items[0].Authors[0].Name)
		assert.Equal(t, "Ben", feed.Items[0].Authors[1].Name)

		feed.Items[0].Authors[0].Name = "Changed"
		assert.Equal(t, "Ann", feed.Authors[0].Name)
		assert.Equal(t, "Ann", feed.Items[1].Authors[0].Name)
	})

	t.Run("Empty top-level authors leaves omitted item authors nil", func(t *testing.T) {
		in := `{"version":"https://jsonfeed.org/version/1.1","title":"t",
 "authors":[],
 "items":[{"id":"1","content_text":"x"}]}`

		feed := translate(in)
		require.Len(t, feed.Items, 1)
		assert.Nil(t, feed.Items[0].Authors)
	})
}

// Categories from itunes:keywords trim surrounding whitespace and drop empty
// entries at both feed and item level (issue #367).
func TestITunesKeywordsCategories(t *testing.T) {
	in := `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd">
		<channel>
			<title>t</title>
			<itunes:keywords> news, politics , , tech </itunes:keywords>
			<item>
				<title>trimmed and empties dropped</title>
				<itunes:keywords>a,,c, d </itunes:keywords>
			</item>
			<item>
				<title>only separators</title>
				<itunes:keywords> , , </itunes:keywords>
			</item>
		</channel>
	</rss>`

	rssFeed, err := rss.NewParser().Parse(strings.NewReader(in))
	require.NoError(t, err)
	require.NotNil(t, rssFeed)

	var def gofeed.DefaultRSSTranslator
	feed, err := def.Translate(rssFeed, nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"news", "politics", "tech"}, feed.Categories)
	require.Len(t, feed.Items, 2)
	assert.Equal(t, []string{"a", "c", "d"}, feed.Items[0].Categories)
	assert.Nil(t, feed.Items[1].Categories)
}

// An RSS item with an embedded atom:link falls back to it for Item.Link and
// collects alternate/self links into Item.Links, mirroring feed-level links
// (issue #369).
func TestRSSItemAtomLinkFallback(t *testing.T) {
	in := `<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
		<channel>
			<title>t</title>
			<atom:link rel="alternate" href="https://example.com/"/>
			<item>
				<title>alternate only</title>
				<atom:link rel="alternate" href="https://example.com/1"/>
			</item>
			<item>
				<title>omitted rel defaults to alternate</title>
				<atom:link href="https://example.com/2"/>
			</item>
			<item>
				<title>plain link takes precedence and atom links still collect</title>
				<link>https://example.com/3</link>
				<atom:link rel="alternate" href="https://example.com/3-alt"/>
				<atom:link rel="self" href="https://example.com/3-self"/>
				<atom:link rel="replies" href="https://example.com/3-replies"/>
			</item>
			<item>
				<title>non-alternate rels do not populate Link</title>
				<atom:link rel="self" href="https://example.com/4-self"/>
				<atom:link rel="enclosure" href="https://example.com/4.mp3"/>
			</item>
		</channel>
	</rss>`

	rssFeed, err := rss.NewParser().Parse(strings.NewReader(in))
	require.NoError(t, err)
	require.NotNil(t, rssFeed)

	var def gofeed.DefaultRSSTranslator
	feed, err := def.Translate(rssFeed, nil)
	require.NoError(t, err)

	assert.Equal(t, "https://example.com/", feed.Link)
	require.Len(t, feed.Items, 4)

	assert.Equal(t, "https://example.com/1", feed.Items[0].Link)
	assert.Equal(t, []string{"https://example.com/1"}, feed.Items[0].Links)

	assert.Equal(t, "https://example.com/2", feed.Items[1].Link)
	assert.Equal(t, []string{"https://example.com/2"}, feed.Items[1].Links)

	assert.Equal(t, "https://example.com/3", feed.Items[2].Link)
	assert.Equal(t, []string{"https://example.com/3", "https://example.com/3-alt", "https://example.com/3-self"}, feed.Items[2].Links)

	assert.Empty(t, feed.Items[3].Link)
	assert.Equal(t, []string{"https://example.com/4-self"}, feed.Items[3].Links)
}

// Per RFC 4287 §4.1.2 / §4.2.1, an Atom entry without its own authors inherits
// from atom:source, then from the containing atom:feed (issue #394).
func TestAtomEntryAuthorInheritance(t *testing.T) {
	in := `<feed xmlns="http://www.w3.org/2005/Atom">
		<title>Example Feed</title>
		<id>urn:uuid:1</id>
		<updated>2026-01-01T00:00:00Z</updated>
		<author><name>Feed Author</name><uri>https://example.org/feed</uri></author>
		<entry>
			<title>Own author</title>
			<id>urn:uuid:2</id>
			<updated>2026-01-01T00:00:00Z</updated>
			<author><name>Entry Author</name></author>
		</entry>
		<entry>
			<title>Source author</title>
			<id>urn:uuid:3</id>
			<updated>2026-01-01T00:00:00Z</updated>
			<source>
				<id>urn:uuid:src</id>
				<author><name>Source Author</name></author>
			</source>
		</entry>
		<entry>
			<title>Feed fallback</title>
			<id>urn:uuid:4</id>
			<updated>2026-01-01T00:00:00Z</updated>
		</entry>
	</feed>`

	rssFeed, err := atom.NewParser().Parse(strings.NewReader(in))
	require.NoError(t, err)
	require.NotNil(t, rssFeed)

	var def gofeed.DefaultAtomTranslator
	feed, err := def.Translate(rssFeed, nil)
	require.NoError(t, err)

	require.Len(t, feed.Items[0].Authors, 1)
	assert.Equal(t, "Entry Author", feed.Items[0].Author.Name)

	require.Len(t, feed.Items[1].Authors, 1)
	assert.Equal(t, "Source Author", feed.Items[1].Author.Name)

	require.Len(t, feed.Items[2].Authors, 1)
	assert.Equal(t, "Feed Author", feed.Items[2].Author.Name)
	assert.Equal(t, "https://example.org/feed", feed.Items[2].Author.URL)
}

// Apple Podcasts' official lowercase iTunes namespace URI must map to the
// canonical "itunes" prefix regardless of the local XML prefix (issue #401).
func TestLowercaseITunesNamespaceURI(t *testing.T) {
	in := `<rss version="2.0" xmlns:pod="http://www.itunes.com/dtds/podcast-1.0.dtd">
		<channel>
			<title>Show</title>
			<pod:author>Host</pod:author>
			<pod:image href="https://example.org/art.jpg"/>
			<item>
				<title>Ep 1</title>
				<pod:duration>1234</pod:duration>
			</item>
		</channel>
	</rss>`

	rssFeed, err := rss.NewParser().Parse(strings.NewReader(in))
	require.NoError(t, err)
	require.NotNil(t, rssFeed)

	var def gofeed.DefaultRSSTranslator
	feed, err := def.Translate(rssFeed, nil)
	require.NoError(t, err)

	require.NotNil(t, feed.ITunesExt)
	assert.Equal(t, "Host", feed.ITunesExt.Author)
	require.NotNil(t, feed.Author)
	assert.Equal(t, "Host", feed.Author.Name)
	require.NotNil(t, feed.Image)
	assert.Equal(t, "https://example.org/art.jpg", feed.Image.URL)
	require.Len(t, feed.Items, 1)
	require.NotNil(t, feed.Items[0].ITunesExt)
	assert.Equal(t, "1234", feed.Items[0].ITunesExt.Duration)
}
