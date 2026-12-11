package rss

import (
	"fmt"
	"io"
	"iter"
	"maps"
	"strings"
	"time"

	"github.com/dsh2dsh/gofeed/v2/atom"
	"github.com/dsh2dsh/gofeed/v2/ext"
	"github.com/dsh2dsh/gofeed/v2/internal/date"
	"github.com/dsh2dsh/gofeed/v2/internal/dublincore"
	"github.com/dsh2dsh/gofeed/v2/internal/itunes"
	"github.com/dsh2dsh/gofeed/v2/internal/media"
	"github.com/dsh2dsh/gofeed/v2/internal/parsers"
	"github.com/dsh2dsh/gofeed/v2/internal/xml"
	"github.com/dsh2dsh/gofeed/v2/options"
)

var emptyAttrs = map[string]string{}

// Parser is a RSS Parser
type Parser struct {
	p    *xml.Parser
	feed *Feed
	err  error

	opts options.Parse
	atom *atom.ExtensionParser
}

// NewParser creates a new RSS parser
func NewParser() *Parser { return &Parser{} }

// Parse parses an xml feed into an rss.Feed
func (self *Parser) Parse(r io.Reader, opts ...options.Option) (*Feed, error) {
	self.opts.Apply(opts...)
	self.p = xml.NewParser(r, opts...)
	self.atom = atom.NewExtension(self.p, options.From(self.opts))

	if _, err := self.p.FindRoot(); err != nil {
		return nil, fmt.Errorf("gofeed/rss: %w", err)
	}

	self.root(self.p.Name)
	if err := self.Err(); err != nil {
		return nil, err
	}
	return self.feed, nil
}

func (self *Parser) Err() error {
	switch {
	case self.err != nil:
		return self.err
	case self.p.Err() != nil:
		return fmt.Errorf("gofeed/rss: xml parser errored: %w", self.p.Err())
	}
	return nil
}

func (self *Parser) root(name string) {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return
	}

	self.feed = &Feed{Version: self.version(name)}

	for name := range children {
		// Skip any extensions found in the feed root.
		switch self.namespacePrefix() {
		case "":
		default:
			self.p.Skip(name)
			continue
		}

		switch name {
		case "channel":
			self.channel(name)
		case "item":
			self.feed.Items = self.appendItem(name, self.feed.Items)
		case "textinput":
			self.feed.TextInput = self.textInput(name)
		case "image":
			self.feed.Image = self.image(name)
		default:
			self.p.Skip(name)
		}
	}

	if self.err != nil || self.feed.AtomExt == nil {
		return
	}
	self.feed.AtomLinks = self.feed.AtomExt.Links
}

func (self *Parser) namespacePrefix() string {
	switch ns := self.p.NamespacePrefix(); ns {
	case "", "rss", "rss09", "rss09alt", "rdf", "content":
		return ""
	default:
		return ns
	}
}

func (self *Parser) makeChildrenSeq(name string) iter.Seq[string] {
	children, err := self.p.MakeChildrenSeq(name)
	if err != nil {
		self.err = err
		return nil
	}

	return func(yield func(string) bool) {
		for name := range children {
			if err := self.Err(); err != nil {
				self.err = err
				return
			}

			self.p.ResolveAttrs()
			if !yield(name) {
				break
			}
		}

		if err := self.Err(); err != nil {
			self.err = err
			return
		}
	}
}

func (self *Parser) channel(name string) {
	if self.feed.Version == "" {
		self.feed.Version = self.version("rdf")
	}

	children := self.makeChildrenSeq(name)
	if children == nil {
		return
	}

	for name := range children {
		self.channelBody(name)
	}
}

func (self *Parser) channelBody(name string) {
	rss := self.feed
	if self.parseChannelExt(name, rss) {
		return
	}

	switch name {
	case "title":
		rss.Title = self.p.Text()
	case "description":
		rss.Description = self.p.Text()
	case "link":
		rss.Links = self.appendLink(name, rss.Links)
	case "language":
		rss.Language = self.p.Text()
	case "copyright":
		rss.Copyright = self.p.Text()
	case "managingeditor":
		rss.ManagingEditor = self.p.Text()
	case "webmaster":
		rss.WebMaster = self.p.Text()
	case "pubdate":
		rss.PubDate, rss.PubDateParsed = self.parseDate(name)
	case "lastbuilddate":
		rss.LastBuildDate, rss.LastBuildDateParsed = self.parseDate(name)
	case "generator":
		rss.Generator = self.p.Text()
	case "docs":
		rss.Docs = self.p.TextURL()
	case "ttl":
		rss.TTL = self.p.Text()
	case "rating":
		rss.Rating = self.p.Text()
	case "skiphours":
		rss.SkipHours = self.appendSkip(name, "hour", rss.SkipHours)
	case "skipdays":
		rss.SkipDays = self.appendSkip(name, "day", rss.SkipDays)
	case "item":
		rss.Items = self.appendItem(name, rss.Items)
	case "cloud":
		rss.Cloud = self.cloud(name)
	case "category":
		rss.Categories = self.appendCategory(name, rss.Categories)
	case "image":
		rss.Image = self.image(name)
	case "textinput":
		rss.TextInput = self.textInput(name)
	case "items":
		// Skip RDF items element - it's a structural element
		// that contains item references, not actual content
		self.p.Skip(name)
	default:
		// For non-standard RSS channel elements, add them to extensions
		// under a special "_custom" namespace prefix
		if e, ok := self.parseCustomExtInto(name, rss.Extensions); ok {
			rss.Extensions = e
		}
	}
}

func (self *Parser) appendItem(name string, items []*Item) []*Item {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return items
	}
	item := new(Item)

	if ns := self.p.NamespacePrefix(); ns == "rss" {
		about := self.p.LookupAttribute("about", self.p.WithNamespacePrefix("rdf"))
		if about != "" {
			item.GUID = &GUID{Value: about}
		}
	}

	for name := range children {
		self.itemBody(name, item)
	}

	if self.err != nil {
		return items
	}

	if item.AtomExt != nil {
		item.AtomLinks = item.AtomExt.Links
	}
	return append(items, item)
}

func (self *Parser) itemBody(name string, item *Item) {
	if self.parseItemExt(name, item) {
		return
	}

	var intoCustom bool

	switch name {
	case "title":
		item.Title = self.p.Text()
	case "description":
		item.Description = self.p.Text()
	case "encoded":
		if self.p.NamespacePrefix() == "content" {
			item.Content = self.p.Text()
		} else {
			intoCustom = true
		}
	case "link":
		item.Links = self.appendLink(name, item.Links)
	case "author":
		item.Author = self.p.Text()
	case "comments":
		item.Comments = self.p.TextURL()
	case "pubdate":
		item.PubDate, item.PubDateParsed = self.parseDate(name)
	case "source":
		item.Source = self.source(name)
	case "enclosure":
		item.Enclosure = self.enclosure(name)
	case "guid":
		item.GUID = self.guid(name)
	case "category":
		item.Categories = self.appendCategory(name, item.Categories)
	default:
		// For non-standard RSS elements, add them to extensions
		// under a special "_custom" namespace prefix
		intoCustom = true
	}

	if !intoCustom {
		return
	}

	if e, ok := self.parseCustomExtInto(name, item.Extensions); ok {
		item.Extensions = e
	}
}

func (self *Parser) appendLink(name string, links []string) []string {
	var url string
	err := self.p.WithText(name,
		func() error {
			url = self.p.Attribute("href")
			return nil
		},
		func(s string) error {
			if s != "" {
				url = s
			}
			return nil
		})
	if err != nil {
		self.err = err
		return links
	}

	u, err := self.p.XmlBaseResolveUrl(url)
	if err == nil && u != nil {
		url = u.String()
	}
	return append(links, url)
}

func (self *Parser) parseDate(name string) (string, *time.Time) {
	var result string
	err := self.p.WithText(name, nil, func(s string) error {
		result = s
		return nil
	})
	if err != nil {
		self.err = err
		return "", nil
	}

	date, err := date.Parse(result)
	if err != nil {
		return result, nil
	}

	utcDate := date.UTC()
	return result, &utcDate
}

func (self *Parser) source(name string) (source *Source) {
	err := self.p.WithText(name,
		func() error {
			source = &Source{URL: self.p.Attribute("url")}
			return nil
		},
		func(s string) error {
			source.Title = s
			return nil
		})
	if err != nil {
		self.err = err
		return nil
	}
	return source
}

func (self *Parser) enclosure(name string) *Enclosure {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return nil
	}

	enclosure := self.makeEnclosure()
	for name := range children {
		// Ignore any enclosure tag
		self.p.Skip(name)
	}

	if self.err != nil {
		return nil
	}
	return enclosure
}

func (self *Parser) makeEnclosure() *Enclosure {
	enclosure := new(Enclosure)
	for name, value := range self.p.AttributeSeq() {
		switch name {
		case "url":
			enclosure.URL = value
		case "length":
			enclosure.Length = value
		case "type":
			enclosure.Type = value
		}
	}
	return enclosure
}

func (self *Parser) image(name string) *Image {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return nil
	}

	image := new(Image)
	for name := range children {
		self.imageBody(name, image)
	}

	if self.err != nil {
		return nil
	}
	return image
}

func (self *Parser) imageBody(name string, image *Image) {
	switch name {
	case "url":
		image.URL = self.p.TextURL()
	case "title":
		image.Title = self.p.Text()
	case "link":
		image.Link = self.p.TextURL()
	case "width":
		image.Width = self.p.Text()
	case "height":
		image.Height = self.p.Text()
	case "description":
		image.Description = self.p.Text()
	default:
		self.p.Skip(name)
	}
}

func (self *Parser) guid(name string) (guid *GUID) {
	err := self.p.WithText(name,
		func() error {
			guid = &GUID{IsPermalink: self.p.Attribute("ispermalink")}
			if guid.IsPermalink == "" {
				guid.IsPermalink = "true"
			}
			return nil
		},
		func(s string) error {
			guid.Value = s
			return nil
		})
	if err != nil {
		self.err = err
		return nil
	}
	return guid
}

func (self *Parser) appendCategory(name string, categories []*Category,
) []*Category {
	var c Category
	err := self.p.WithText(name,
		func() error {
			c.Domain = self.p.Attribute("domain")
			return nil
		},
		func(s string) error {
			c.Value = s
			return nil
		})
	if err != nil {
		self.err = err
		return categories
	}

	if c.Value == "" {
		return categories
	}
	return append(categories, &c)
}

func (self *Parser) textInput(name string) (ti *TextInput) {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return nil
	}

	ti = new(TextInput)
	for name := range children {
		self.textInputBody(name, ti)
	}

	if self.err != nil {
		return nil
	}
	return ti
}

func (self *Parser) textInputBody(name string, ti *TextInput) {
	switch name {
	case "title":
		ti.Title = self.p.Text()
	case "description":
		ti.Description = self.p.Text()
	case "name":
		ti.Name = self.p.Text()
	case "link":
		link := self.p.Text()
		if link != "" {
			u, err := self.p.XmlBaseResolveUrl(link)
			if err == nil && u != nil {
				link = u.String()
			}
		}
		ti.Link = link
	default:
		self.p.Skip(name)
	}
}

func (self *Parser) appendSkip(name, unit string, values []string) []string {
	children := self.makeChildrenSeq(name)
	if children == nil {
		return values
	}

	for name := range children {
		switch name {
		case unit:
			s := self.p.Text()
			if self.p.Err() == nil {
				values = append(values, s)
			}
		default:
			self.p.Skip(name)
		}
	}
	return values
}

func (self *Parser) cloud(name string) (cloud *Cloud) {
	err := self.p.WithSkip(name, func() error {
		cloud = self.makeCloud()
		return nil
	})
	if err != nil {
		self.err = err
		return nil
	}
	return cloud
}

func (self *Parser) makeCloud() *Cloud {
	cloud := new(Cloud)
	for name, value := range self.p.AttributeSeq() {
		switch name {
		case "domain":
			cloud.Domain = value
		case "port":
			cloud.Port = value
		case "path":
			cloud.Path = value
		case "registerprocedure":
			cloud.RegisterProcedure = value
		case "protocol":
			cloud.Protocol = value
		}
	}
	return cloud
}

func (self *Parser) version(name string) string {
	if strings.EqualFold(name, "rss") {
		return self.p.Attribute("version")
	} else if !strings.EqualFold(name, "rdf") {
		return ""
	}

	switch self.p.NamespacePrefix() {
	case "rss":
		return "1.0"
	case "rss09", "rss09alt":
		return "0.9"
	}

	for space := range self.p.Spaces {
		switch parsers.PrefixForNamespace(space, self.p.XMLPullParser) {
		case "rss":
			return "1.0"
		case "rss09", "rss09alt":
			return "0.9"
		}
	}
	return ""
}

func (self *Parser) parseCustomExtInto(name string, extensions ext.Extensions,
) (ext.Extensions, bool) {
	if self.opts.SkipUnknownElements {
		self.p.Skip(name)
		return extensions, false
	}

	custom := ext.Extension{Name: self.p.Name, Attrs: emptyAttrs}
	// Copy attributes
	if n := len(self.p.Attrs); n != 0 {
		custom.Attrs = make(map[string]string, n)
		maps.Insert(custom.Attrs, self.p.AttributeSeq())
	}

	err := self.p.WithText(name, nil, func(s string) error {
		custom.Value = s
		return nil
	})
	if err != nil {
		self.err = err
		return extensions, false
	}

	// Initialize extensions map if needed
	const customKey = "_custom"
	if extensions == nil {
		extensions = ext.Extensions{customKey: {self.p.Name: {custom}}}
	} else if m, ok := extensions[customKey]; !ok {
		extensions[customKey] = map[string][]ext.Extension{self.p.Name: {custom}}
	} else {
		m[self.p.Name] = append(m[self.p.Name], custom)
	}
	return extensions, true
}

func (self *Parser) parseChannelExt(name string, rss *Feed) bool {
	switch self.namespacePrefix() {
	case "":
		return false
	case "dc":
		rss.DublinCoreExt = self.dublinCore(rss.DublinCoreExt)
	case "itunes":
		rss.ITunesExt = self.itunesFeed(rss.ITunesExt)
	case "media":
		rss.Media = self.media(rss.Media)
	case "atom", "atom10", "atom03":
		rss.AtomExt = self.atomFeed(rss.AtomExt)
	default:
		rss.Extensions = self.extensions(name, rss.Extensions)
	}
	return true
}

func (self *Parser) atomFeed(feed *atom.Feed) *atom.Feed {
	feed, err := self.atom.ParseFeed(feed)
	if err != nil {
		self.err = err
	}
	return feed
}

func (self *Parser) dublinCore(dc *ext.DublinCoreExtension,
) *ext.DublinCoreExtension {
	dc, err := dublincore.Parse(self.p, dc)
	if err != nil {
		self.err = err
	}
	return dc
}

func (self *Parser) itunesFeed(feed *ext.ITunesFeedExtension,
) *ext.ITunesFeedExtension {
	feed, err := itunes.ParseFeed(self.p, feed)
	if err != nil {
		self.err = err
	}
	return feed
}

func (self *Parser) extensions(name string, e ext.Extensions) ext.Extensions {
	if self.opts.SkipUnknownElements {
		self.p.Skip(name)
		return e
	}

	e, err := parsers.ParseExtension(e, self.p.XMLPullParser)
	if err != nil {
		self.err = err
	}
	return e
}

func (self *Parser) parseItemExt(name string, item *Item) bool {
	switch self.namespacePrefix() {
	case "":
		return false
	case "dc":
		item.DublinCoreExt = self.dublinCore(item.DublinCoreExt)
	case "itunes":
		item.ITunesExt = self.itunesItem(item.ITunesExt)
	case "media":
		item.Media = self.media(item.Media)
	case "atom", "atom10", "atom03":
		item.AtomExt = self.atomEntry(item.AtomExt)
	default:
		item.Extensions = self.extensions(name, item.Extensions)
	}
	return true
}

func (self *Parser) atomEntry(entry *atom.Entry) *atom.Entry {
	entry, err := self.atom.ParseEntry(entry)
	if err != nil {
		self.err = err
	}
	return entry
}

func (self *Parser) itunesItem(item *ext.ITunesItemExtension,
) *ext.ITunesItemExtension {
	item, err := itunes.ParseItem(self.p, item)
	if err != nil {
		self.err = err
	}
	return item
}

func (self *Parser) media(item *ext.Media) *ext.Media {
	item, err := media.Parse(self.p, item)
	if err != nil {
		self.err = err
	}
	return item
}
