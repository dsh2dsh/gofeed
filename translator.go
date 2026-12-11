package gofeed

import (
	"errors"
	"slices"
	"strconv"

	"github.com/dsh2dsh/gofeed/v2/atom"
	"github.com/dsh2dsh/gofeed/v2/internal/parsers"
	"github.com/dsh2dsh/gofeed/v2/json"
	"github.com/dsh2dsh/gofeed/v2/options"
	"github.com/dsh2dsh/gofeed/v2/rss"
)

// Translator converts a particular feed (atom.Feed or rss.Feed of json.Feed)
// into the generic Feed struct
type Translator interface {
	Translate(feed any, opts *options.Parse) (*Feed, error)
}

// DefaultRSSTranslator converts an rss.Feed struct
// into the generic Feed struct.
//
// This default implementation defines a set of
// mapping rules between rss.Feed -> Feed
// for each of the fields in Feed.
type DefaultRSSTranslator struct{}

// Translate converts an RSS feed into the universal
// feed type.
func (t *DefaultRSSTranslator) Translate(feed any, opts *options.Parse) (*Feed, error) {
	rss, found := feed.(*rss.Feed)
	if !found {
		return nil, errors.New("Feed did not match expected type of *rss.Feed")
	}

	translated := &Feed{
		Title:           rss.GetTitle(),
		Description:     rss.GetDescription(),
		Link:            rss.Link(),
		Links:           slices.Collect(rss.LinkSeq()),
		FeedLink:        rss.FeedLink(),
		Updated:         rss.GetUpdated(),
		UpdatedParsed:   rss.GetUpdatedParsed(),
		Published:       rss.PubDate,
		PublishedParsed: rss.PubDateParsed,
		Authors:         t.feedAuthors(rss),
		Language:        rss.GetLanguage(),
		Image:           t.feedImage(rss),
		Copyright:       rss.GetCopyright(),
		Generator:       rss.Generator,
		Categories:      slices.Collect(rss.AllCategories()),
		Items:           t.feedItems(rss),
		AtomExt:         rss.AtomExt,
		ITunesExt:       rss.ITunesExt,
		DublinCoreExt:   rss.DublinCoreExt,
		Extensions:      rss.Extensions,
		FeedVersion:     rss.Version,
		FeedType:        "rss",
	}

	if len(translated.Authors) != 0 {
		translated.Author = translated.Authors[0]
	}
	return translated, nil
}

func (t *DefaultRSSTranslator) translateFeedItem(rssItem *rss.Item) *Item {
	item := &Item{
		Title:           rssItem.GetTitle(),
		Description:     rssItem.GetDescription(),
		Content:         rssItem.GetContent(),
		Link:            rssItem.Link(),
		Links:           slices.Collect(rssItem.AllLinks()),
		Updated:         rssItem.GetUpdated(),
		UpdatedParsed:   rssItem.GetUpdatedParsed(),
		Published:       rssItem.GetPublished(),
		PublishedParsed: rssItem.GetPublishedParsed(),
		GUID:            rssItem.GetGUID(),
		Image:           t.itemImage(rssItem),
		Categories:      slices.Collect(rssItem.AllCategories()),
		Enclosures:      t.itemEnclosures(rssItem),
		AtomExt:         rssItem.AtomExt,
		DublinCoreExt:   rssItem.DublinCoreExt,
		ITunesExt:       rssItem.ITunesExt,
		Extensions:      rssItem.Extensions,
	}

	item.Authors = t.itemAuthors(rssItem)
	if len(item.Authors) != 0 {
		item.Author = item.Authors[0]
	}
	return item
}

func (t *DefaultRSSTranslator) feedAuthors(rss *rss.Feed) []*Person {
	if name, address, ok := rss.GetAuthor(); ok {
		return []*Person{{Name: name, Email: address}}
	}

	atomFeed := rss.AtomExt
	if atomFeed == nil || len(atomFeed.Authors) == 0 {
		return nil
	}

	authors := atomFeed.Authors
	persons := make([]*Person, len(authors))
	for i, a := range authors {
		persons[i] = &Person{
			Name:  a.Name,
			Email: a.Email,
			URL:   a.URI,
		}
	}
	return persons
}

func (t *DefaultRSSTranslator) feedImage(rss *rss.Feed) *Image {
	if img := rss.GetImage(); img != nil {
		return &Image{Title: img.Title, URL: img.URL}
	}
	return nil
}

func (t *DefaultRSSTranslator) feedItems(rss *rss.Feed) []*Item {
	if len(rss.Items) == 0 {
		return nil
	}

	items := make([]*Item, len(rss.Items))
	for i, item := range rss.Items {
		items[i] = t.translateFeedItem(item)
	}
	return items
}

func (t *DefaultRSSTranslator) itemAuthors(rssItem *rss.Item) []*Person {
	var persons []*Person
	if name, address, ok := rssItem.GetAuthor(); ok {
		return []*Person{{Name: name, Email: address}}
	}

	atomItem := rssItem.AtomExt
	if atomItem == nil {
		return nil
	}

	authors := atomItem.Authors
	if len(authors) == 0 && atomItem.Source != nil {
		authors = atomItem.Source.Authors
	}

	if len(authors) == 0 {
		return nil
	}

	persons = make([]*Person, len(authors))
	for i, a := range authors {
		persons[i] = &Person{
			Name:  a.Name,
			Email: a.Email,
			URL:   a.URI,
		}
	}
	return persons
}

func (t *DefaultRSSTranslator) itemImage(rssItem *rss.Item) *Image {
	if s := rssItem.ImageURL(); s != "" {
		return &Image{URL: s}
	}
	return nil
}

func (t *DefaultRSSTranslator) itemEnclosures(rssItem *rss.Item) []*Enclosure {
	enc := rssItem.Enclosure
	if enc == nil {
		return nil
	}

	return []*Enclosure{
		{
			URL:    enc.URL,
			Type:   enc.Type,
			Length: enc.Length,
		},
	}
}

// DefaultAtomTranslator converts an atom.Feed struct
// into the generic Feed struct.
//
// This default implementation defines a set of
// mapping rules between atom.Feed -> Feed
// for each of the fields in Feed.
type DefaultAtomTranslator struct{}

// Translate converts an Atom feed into the universal
// feed type.
func (t *DefaultAtomTranslator) Translate(feed any, opts *options.Parse) (*Feed, error) {
	atom, found := feed.(*atom.Feed)
	if !found {
		return nil, errors.New("Feed did not match expected type of *atom.Feed")
	}

	translated := &Feed{
		Title:         atom.Title,
		Description:   atom.Subtitle,
		Link:          atom.GetLink(),
		FeedLink:      atom.GetFeedLink(),
		Links:         atom.GetLinks(),
		Updated:       atom.Updated,
		UpdatedParsed: atom.UpdatedParsed,
		Authors:       t.feedAuthors(atom),
		Language:      atom.Language,
		Image:         t.feedImage(atom),
		Copyright:     atom.Rights,
		Categories:    atom.GetCategories(),
		Generator:     atom.GetGenerator(),
		Extensions:    atom.Extensions,
		FeedVersion:   atom.Version,
		FeedType:      "atom",
	}
	translated.Items = t.feedItems(atom, translated)

	if len(translated.Authors) != 0 {
		translated.Author = translated.Authors[0]
	}
	return translated, nil
}

func (t *DefaultAtomTranslator) feedItem(entry *atom.Entry, feed *Feed) *Item {
	item := &Item{
		Title:           entry.Title,
		Description:     entry.Summary,
		Content:         entry.GetContent(),
		Link:            entry.GetLink(),
		Links:           entry.GetLinks(),
		Updated:         entry.Updated,
		UpdatedParsed:   entry.UpdatedParsed,
		Published:       entry.GetPublished(),
		PublishedParsed: entry.GetPublishedParsed(),
		Authors:         t.itemAuthors(entry),
		GUID:            entry.ID,
		Categories:      entry.GetCategories(),
		Enclosures:      t.itemEnclosures(entry),
		Extensions:      entry.Extensions,
	}

	authors := t.itemAuthors(entry)
	if len(authors) == 0 {
		authors = feed.Authors
	}
	item.Authors = authors

	if len(authors) != 0 {
		item.Author = authors[0]
	}
	return item
}

func (t *DefaultAtomTranslator) feedAuthors(atom *atom.Feed) []*Person {
	if len(atom.Authors) == 0 {
		return nil
	}

	authors := make([]*Person, len(atom.Authors))
	for i, a := range atom.Authors {
		authors[i] = &Person{
			Name:  a.Name,
			Email: a.Email,
			URL:   a.URI,
		}
	}
	return authors
}

func (t *DefaultAtomTranslator) feedImage(atom *atom.Feed) *Image {
	if s := atom.ImageURL(); s != "" {
		return &Image{URL: s}
	}
	return nil
}

func (t *DefaultAtomTranslator) feedItems(atom *atom.Feed, feed *Feed) []*Item {
	items := make([]*Item, len(atom.Entries))
	for i, entry := range atom.Entries {
		items[i] = t.feedItem(entry, feed)
	}
	return items
}

func (t *DefaultAtomTranslator) itemAuthors(entry *atom.Entry) []*Person {
	authors := entry.Authors
	if len(authors) == 0 && entry.Source != nil {
		authors = entry.Source.Authors
	}

	if len(authors) == 0 {
		return nil
	}

	persons := make([]*Person, len(authors))
	for i, a := range authors {
		persons[i] = &Person{Name: a.Name, Email: a.Email, URL: a.URI}
	}
	return persons
}

func (t *DefaultAtomTranslator) itemEnclosures(entry *atom.Entry) []*Enclosure {
	if len(entry.Links) == 0 {
		return nil
	}

	var enclosures []*Enclosure
	for _, e := range entry.Links {
		if e.Rel != "enclosure" {
			continue
		}
		enclosures = append(enclosures, &Enclosure{
			URL:    e.Href,
			Length: e.Length,
			Type:   e.Type,
		})
	}
	return enclosures
}

// DefaultJSONTranslator converts an json.Feed struct
// into the generic Feed struct.
//
// This default implementation defines a set of
// mapping rules between json.Feed -> Feed
// for each of the fields in Feed.
type DefaultJSONTranslator struct{}

// Translate converts an JSON feed into the universal
// feed type.
func (t *DefaultJSONTranslator) Translate(feed any, opts *options.Parse) (*Feed, error) {
	json, found := feed.(*json.Feed)
	if !found {
		return nil, errors.New("Feed did not match expected type of *json.Feed")
	}

	f := &Feed{
		FeedVersion:     json.Version,
		Title:           json.Title,
		Link:            json.HomePageURL,
		FeedLink:        json.FeedURL,
		Links:           json.GetLinks(),
		Description:     json.Description,
		Image:           t.feedImage(json),
		Author:          t.feedAuthor(json),
		Authors:         t.feedAuthors(json),
		Language:        json.Language,
		Updated:         json.GetUpdated(),
		UpdatedParsed:   json.GetUpdatedParsed(),
		Published:       json.GetPublished(),
		PublishedParsed: json.GetPublishedParsed(),
		FeedType:        "json",

		// TODO UserComment is missing in global Feed
		// TODO NextURL is missing in global Feed
		// TODO Favicon is missing in global Feed
		// TODO Exipred is missing in global Feed
		// TODO Hubs is not supported in json.Feed
		// TODO Extensions is not supported in json.Feed
	}
	f.Items = t.feedItems(json, f)

	return f, nil
}

func (t *DefaultJSONTranslator) feedItem(jsonItem *json.Item, feed *Feed) *Item {
	item := &Item{
		GUID:            jsonItem.ID,
		Link:            jsonItem.URL,
		Links:           jsonItem.Links(),
		Title:           jsonItem.Title,
		Content:         jsonItem.Content(),
		Description:     jsonItem.Summary,
		Image:           t.itemImage(jsonItem),
		Published:       jsonItem.DatePublished,
		PublishedParsed: jsonItem.PublishedParsed(),
		Updated:         jsonItem.DateModified,
		UpdatedParsed:   jsonItem.UpdatedParsed(),
		Author:          t.itemAuthor(jsonItem),
		Authors:         t.itemAuthors(jsonItem),
		Categories:      jsonItem.Tags,
		Enclosures:      t.itemEnclosures(jsonItem),
	}

	inheritFeedAuthors(feed, item)
	return item
}

func inheritFeedAuthors(feed *Feed, item *Item) {
	if item.Author != nil || item.Authors != nil {
		return
	}

	if feed.Author != nil {
		item.Author = new(*feed.Author)
	}

	if len(feed.Authors) != 0 {
		authors := slices.Clone(feed.Authors)
		for i, a := range authors {
			authors[i] = new(*a)
		}
		item.Authors = authors
	}
}

func (t *DefaultJSONTranslator) feedAuthor(json *json.Feed) *Person {
	if json.Author == nil {
		return nil
	}

	name, address := parsers.ParseNameAddress(json.Author.Name)
	// Author.URL is missing in global feed
	// Author.Avatar is missing in global feed
	return &Person{Name: name, Email: address, URL: json.Author.URL}
}

func (t *DefaultJSONTranslator) feedAuthors(json *json.Feed) []*Person {
	if json.Authors != nil {
		authors := make([]*Person, len(json.Authors))
		for i, a := range json.Authors {
			name, address := parsers.ParseNameAddress(a.Name)
			authors[i] = &Person{Name: name, Email: address, URL: a.URL}
		}
		return authors
	}

	if author := t.feedAuthor(json); author != nil {
		return []*Person{author}
	}

	// Author.URL is missing in global feed
	// Author.Avatar is missing in global feed
	return nil
}

func (t *DefaultJSONTranslator) feedImage(json *json.Feed) *Image {
	// Using the Icon rather than the image
	//
	// icon (optional, string) is the URL of an image for the feed suitable to be
	// used in a timeline. It should be square and relatively large — such as 512
	// x 512
	if json.Icon != "" {
		return &Image{URL: json.Icon}
	}
	return nil
}

func (t *DefaultJSONTranslator) feedItems(json *json.Feed, feed *Feed) []*Item {
	items := make([]*Item, len(json.Items))
	for i, it := range json.Items {
		items[i] = t.feedItem(it, feed)
	}
	return items
}

func (t *DefaultJSONTranslator) itemAuthor(jsonItem *json.Item) *Person {
	if jsonItem.Author == nil {
		return nil
	}

	name, address := parsers.ParseNameAddress(jsonItem.Author.Name)
	// Author.URL is missing in global feed
	// Author.Avatar is missing in global feed
	return &Person{Name: name, Email: address, URL: jsonItem.Author.URL}
}

func (t *DefaultJSONTranslator) itemAuthors(jsonItem *json.Item) []*Person {
	if jsonItem.Authors != nil {
		authors := make([]*Person, len(jsonItem.Authors))
		for i, a := range jsonItem.Authors {
			name, address := parsers.ParseNameAddress(a.Name)
			authors[i] = &Person{Name: name, Email: address, URL: a.URL}
		}
		return authors
	}

	if author := t.itemAuthor(jsonItem); author != nil {
		return []*Person{author}
	}
	// Author.URL is missing in global feed
	// Author.Avatar is missing in global feed
	return nil
}

func (t *DefaultJSONTranslator) itemImage(jsonItem *json.Item) *Image {
	if s := jsonItem.ImageURL(); s != "" {
		return &Image{URL: s}
	}
	return nil
}

func (t *DefaultJSONTranslator) itemEnclosures(jsonItem *json.Item) []*Enclosure {
	if jsonItem.Attachments == nil {
		return nil
	} else if len(*jsonItem.Attachments) == 0 {
		return nil
	}

	enclosures := make([]*Enclosure, len(*jsonItem.Attachments))
	for i, attachment := range *jsonItem.Attachments {
		enclosures[i] = &Enclosure{
			URL:    attachment.URL,
			Type:   attachment.MimeType,
			Length: strconv.FormatInt(attachment.SizeInBytes, 10),
		}
	}
	return enclosures
}
