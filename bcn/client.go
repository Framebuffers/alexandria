package bcn

// Note on real references: the norm IDs, law numbers and bill numbers here identify public
// records, cited to document how BCN's API behaves. No BCN text is reproduced. Source:
// Biblioteca del Congreso Nacional de Chile, Ley Chile (CC BY-NC-ND 4.0).

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/httpclient"
)

/*
Client handles calls to and from the BCN API. Contains methods to handle all routes from `/bcn/*`
*/
type Client struct {
	BaseURL  string
	Key      string
	services Services
	onCall   func(context.Context)
}

const defaultBaseURL = "https://www.bcn.cl/leychile/api/v1"

// Errors from the client carry no detail from BCN or the HTTP client on purpose:
// BCN takes the key in the URL (?secret=), so a raw error could contain it.
var (
	ErrNoKey       = errors.New("bcn: API key is not set")
	ErrUnavailable = errors.New("bcn: service unavailable")
	ErrNoLawID     = errors.New("bcn: no ID number passed")
	ErrNotFound    = errors.New("bcn: not found")
	// ErrKeyRejected is BCN refusing the key, so trying again cannot help.
	ErrKeyRejected = errors.New("bcn: the key was rejected")
)

// NewClient builds the BCN client once at startup (see services.New). It holds no key: each request
// uses its caller's, through WithKey. An empty baseURL uses BCN's production API.
func NewClient(baseURL string, services Services) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{BaseURL: baseURL, services: services}
}

// OnCall returns a copy of the client that runs fn before every request it sends to BCN.
func (c *Client) OnCall(fn func(context.Context)) *Client {
	counted := *c
	counted.onCall = fn
	return &counted
}

// WithKey returns a copy of the client that calls BCN with key. The client it is called on is
// shared by every request, so it is never changed.
func (c *Client) WithKey(key string) *Client {
	keyed := *c
	keyed.Key = key
	return &keyed
}

/*
 * Process to get data from the BCN:
 * 	1. check for the API key
 * 	2. build the request URL
 * 	3. query using `httpclient` and handle errors
 * 	4. handle your response's body.
 */

/*
Search is a simple text search. It looks up in the BCN any matching norms.

Matches the search service: `/bcn/laws`
*/
func (c *Client) Search(ctx context.Context, text string, limit int) ([]SearchResult, error) {
	q := url.Values{"cadena": {text}}
	if limit > 0 {
		q.Set("cantidad", strconv.Itoa(limit))
	}

	res, err := c.get(ctx, OpSearch, q)
	if err != nil {
		return nil, err
	}

	var out SearchResults
	if err := xml.Unmarshal([]byte(res.Text()), &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return out.Items, nil
}

/*
ListNormIDs lists norm IDs, in BCN's own order. A zero page, perPage or normType is left out, so BCN
uses its own defaults (page 1, 100 per page, every type). BCN has no cap on perPage (500000
returned everything).

Matches the norm IDs service: `/bcn/laws/list/all`
*/
func (c *Client) ListNormIDs(ctx context.Context, page, perPage int, normType NormType) (*SearchNormID, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("pagina", strconv.Itoa(page))
	}
	if perPage > 0 {
		q.Set("cantidad", strconv.Itoa(perPage))
	}
	if normType != "" {
		q.Set("tipo_norma", string(normType))
	}

	res, err := c.get(ctx, OpNormIDs, q)
	if err != nil {
		return nil, err
	}

	var out SearchNormID
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

/*
ListChanges lists the IDs of norms that are new or changed between two dates, as YYYY-MM-DD.
A blank date is left out, so BCN uses yesterday for from and today for to.
BCN ends every list with the same ID, noChangesID, which is not a change, so it is dropped.

Matches the changes service: `/bcn/laws/list/byDateRange`
*/
func (c *Client) ListChanges(ctx context.Context, from, to string) ([]int, error) {
	q := url.Values{}
	if from != "" {
		q.Set("desde", from)
	}
	if to != "" {
		q.Set("hasta", to)
	}

	res, err := c.get(ctx, OpChanges, q)
	if err != nil {
		return nil, err
	}

	var out ChangedNorms
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if n := len(out.IDs); n > 0 && out.IDs[n-1] == noChangesID {
		return out.IDs[:n-1], nil
	}
	return out.IDs, nil
}

/*
ListCategories lists the categories of BCN's selected norms, in BCN's order.

Matches the categories service: `/bcn/laws/list/categories`
*/
func (c *Client) ListCategories(ctx context.Context) ([]Category, error) {
	res, err := c.get(ctx, OpCategories, url.Values{})
	if err != nil {
		return nil, err
	}

	var out Categories
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return out.Items, nil
}

/*
GetCommitteeNorms lists the norms a committee picked as frequently used. For a committee it does
not know, BCN answers 200 with <Normas comision=""/>, so a blank name is ErrNotFound. A named
committee with no norms comes back with an empty list.

Matches the committee norms service: `/bcn/committees/{id}/norms`
*/
func (c *Client) GetCommitteeNorms(ctx context.Context, committeeID int) (*CommitteeNorms, error) {
	if committeeID <= 0 {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpCommitteeNorms, url.Values{"id": {strconv.Itoa(committeeID)}})
	if err != nil {
		return nil, err
	}

	var out CommitteeNorms
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if strings.TrimSpace(out.Name) == "" {
		return nil, ErrNotFound
	}
	return &out, nil
}

/*
ListGroups lists the groups of a category (an idCategoria from the categories service), with the groups
nested inside them. The committees and agreements categories have none and come back as an empty list.

BCN answers <Categorias/> for an unknown category too (agr=999999), so an empty answer is checked
against the categories service: a category it does not list is ErrNotFound.

Matches the groups service: `/bcn/categories/{id}/groups`
*/
func (c *Client) ListGroups(ctx context.Context, categoryID int) ([]Group, error) {
	if categoryID <= 0 {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpGroups, url.Values{"agr": {strconv.Itoa(categoryID)}})
	if err != nil {
		return nil, err
	}

	var out Groups
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if len(out.Items) > 0 {
		return out.Items, nil
	}

	categories, err := c.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	for _, category := range categories {
		if category.ID == categoryID {
			return nil, nil
		}
	}
	return nil, ErrNotFound
}

/*
GetGroupNorms lists summaries of the norms in a group (an idAgrupador from the groups service). For an id
it does not know, BCN answers 200 with <NormasDestacadas/> and no idCategoria, so that is
ErrNotFound. A group it knows with no norms comes back with an empty list.

Matches the group norms service: `/bcn/groups/{id}/norms`
*/
func (c *Client) GetGroupNorms(ctx context.Context, groupID int) (*GroupNorms, error) {
	if groupID <= 0 {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpGroupNorms, url.Values{"idAgrupador": {strconv.Itoa(groupID)}})
	if err != nil {
		return nil, err
	}

	var out GroupNorms
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if out.CategoryID == 0 {
		return nil, ErrNotFound
	}
	return &out, nil
}

/*
ListVersions lists every version of a norm, newest first, and the norm that ended each one. With
partID (an idParte from the norm's text), it lists the versions of that part only. A norm BCN
does not know is HTTP 500 with the body "Error" (seen once, 2026-12-15), which is ErrNotFound.

Matches the versions service: `/bcn/laws/{id}/versions`
*/
func (c *Client) ListVersions(ctx context.Context, idNorma, partID int) (*Versions, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}
	if partID > 0 {
		q.Set("idParte", strconv.Itoa(partID))
	}

	res, err := c.get(ctx, OpVersions, q)
	if err != nil {
		if res != nil && res.Status == http.StatusInternalServerError && strings.TrimSpace(res.Text()) == "Error" {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var out Versions
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

// MaxArticleNumber is how many characters of nroParte BCN reads: it cuts the value to 5 ("11 bis"
// is searched as "11 bi", "PRIMERO" as "PRIME", seen 2026-12-15), and matches numero_parte only.
// A longer value cannot match, so it is not sent.
const MaxArticleNumber = 5

/*
FindArticles finds the parts of a norm that carry a number (versions of one, or siblings such as
"11 bis" for "11"), with their idParte and text. Ask for the plain number: "11 bis" finds nothing,
because the suffix is not part of the number (see Article.OtherNumber). For an unknown norm and for
an unknown number BCN answers 200 with total 0, so both are ErrNotFound.

Matches the articles service: `/bcn/laws/{id}/articles/{number}`
*/
func (c *Client) FindArticles(ctx context.Context, idNorma int, number string) (*Articles, error) {
	number = strings.TrimSpace(number)
	if number == "" || utf8.RuneCountInString(number) > MaxArticleNumber {
		return nil, ErrNotFound
	}
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}
	q.Set("nroParte", number)

	res, err := c.get(ctx, OpArticles, q)
	if err != nil {
		return nil, err
	}

	var out Articles
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if out.Total == 0 {
		return nil, ErrNotFound
	}
	if len(out.Items) == 0 {
		return nil, fmt.Errorf("%w: a total without parts", ErrUnavailable)
	}
	return &out, nil
}

/*
GetTree returns the structure of a norm: paragraphs, articles and transitory provisions, with the
IDs that the norm XML, articles and versions services take as idParte. version is a date (YYYY-MM-DD) from the versions service, or
blank for the current one. An unknown norm, and a date that is not a version, are HTTP 200 with a
plain sentence that starts "Error al obtener la norma" (seen 2026-12-11), which is ErrNotFound.

Matches the norm tree service: `/bcn/laws/{id}/tree`
*/
func (c *Client) GetTree(ctx context.Context, idNorma int, version string) (*Tree, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}
	if version != "" {
		q.Set("idVersion", version)
	}

	res, err := c.get(ctx, OpTree, q)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(strings.TrimSpace(res.Text()), "Error al obtener la norma") {
		return nil, ErrNotFound
	}

	var out Tree
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

/*
GetRelationships returns the norms that link to a norm: those it modifies, regulates or agrees
with, and those that modify, regulate, restate or rectify it. A norm with no links comes back with
every list empty, and so does a missing idNorma, so an all-empty answer is checked against service
80: a norm it does not know is ErrNotFound.

Matches the relationships service: `/bcn/laws/{id}/relationships`
*/
func (c *Client) GetRelationships(ctx context.Context, idNorma int) (*Relationships, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}

	res, err := c.get(ctx, OpRelationships, q)
	if err != nil {
		return nil, err
	}

	var out Relationships
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if !out.Empty() {
		return &out, nil
	}

	if _, err := c.ListVersions(ctx, idNorma, 0); err != nil {
		return nil, err
	}
	return &out, nil
}

/*
GetBillOrigin returns the norm that a bill (a boletín such as "14845-11") became. BCN answers a
bill it has no norm for with status "ok" and a blank id_norma, so that is ErrNotFound, as is a
number that is not shaped like a boletín.

Matches the bill origin service: `/bcn/bills/{boletin}/origin`
*/
func (c *Client) GetBillOrigin(ctx context.Context, boletin string) (*BillOrigin, error) {
	if !billNumber.MatchString(boletin) {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpBillOrigin, url.Values{"boletin": {boletin}})
	if err != nil {
		return nil, err
	}

	var out BillOrigin
	if err := xml.Unmarshal(res.Body, &out); err != nil || strings.TrimSpace(out.Status) != "ok" {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if out.NormID == 0 {
		return nil, ErrNotFound
	}
	return &out, nil
}

/*
ListBillAlterations returns the norms that a bill still in progress would amend. BCN writes this by
hand, and stops showing it once the bill is published as a law, so an empty list does not say
whether the bill is unknown, amends nothing or is already a law.

Matches the bill alterations service: `/bcn/bills/{boletin}/alterations`
*/
func (c *Client) ListBillAlterations(ctx context.Context, boletin string) (*BillAlterations, error) {
	if !billNumber.MatchString(boletin) {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpBillAlterations, url.Values{"boletin": {boletin}})
	if err != nil {
		return nil, err
	}

	out, err := res.JSON[BillAlterations]()
	if err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

/*
GetDOF returns the norm published under a Diario Oficial number (CVE). BCN answers an unknown CVE
with 200 and `{}`, which is ErrNotFound here.

Matches the DOF service: `/bcn/dof/{cve}`
*/
func (c *Client) GetDOF(ctx context.Context, cve int) (*DOFNorm, error) {
	if cve <= 0 {
		return nil, ErrNotFound
	}

	res, err := c.get(ctx, OpDOF, url.Values{"cve": {strconv.Itoa(cve)}})
	if err != nil {
		return nil, err
	}

	out, err := res.JSON[DOFNorm]()
	if err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if out.NormID == 0 {
		return nil, ErrNotFound
	}
	return &out, nil
}

/*
GetHTML takes an idNorma and gets back the raw HTML result of its contents.

Matches the HTML export service. `/bcn/laws/{idNorma}/export/html`
*/
func (c *Client) GetHTML(ctx context.Context, idNorma int) (string, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return "", err
	}

	res, err := c.get(ctx, OpHTML, q)
	if err != nil {
		// BCN answers an unknown norm with HTTP 500 and the body "Error" (seen once, 2026-12-11).
		if res != nil && res.Status == http.StatusInternalServerError && strings.TrimSpace(res.Text()) == "Error" {
			return "", ErrNotFound
		}
		return "", err
	}
	return res.Text(), nil
}

/*
GetPDF takes an idNorma and returns a fully-rendered PDF binary of the norm itself.

Matches the norm PDF service `/bcn/laws/{idNorma}/export/pdf`
*/
func (c *Client) GetPDF(ctx context.Context, idNorma int) ([]byte, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}

	res, err := c.get(ctx, OpPDF, q)
	if err != nil {
		return nil, err
	}
	// For an unknown norm BCN answers 200, labelled as a PDF, with a Python traceback as the body.
	if !bytes.HasPrefix(res.Body, []byte("%PDF-")) {
		return nil, ErrNotFound
	}
	return res.Body, nil
}

/*
GetJSON takes an idNorma and returns the norm's text, structure and metadata as one document.

Matches the norm JSON service `/bcn/laws/{idNorma}/export/json`
*/
func (c *Client) GetJSON(ctx context.Context, idNorma int, opts VersionOptions) (*NormDocument, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}
	opts.apply(q)

	res, err := c.get(ctx, OpJSON, q)
	if err != nil {
		// BCN answers an unknown norm with HTTP 500 and a plain Spanish sentence (seen 2026-12-15).
		if res != nil && res.Status == http.StatusInternalServerError && strings.Contains(res.Text(), "no se encuentra en nuestra Base de Datos") {
			return nil, ErrNotFound
		}
		return nil, err
	}

	doc, err := res.JSON[NormDocument]()
	if err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &doc, nil
}

/*
GetXMLBytes returns XML as is from the BCN.

Matches the norm XML service `/bcn/laws/{id}/export/xml`
*/
func (c *Client) GetXMLBytes(ctx context.Context, idNorma int, opts VersionXMLOptions) ([]byte, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}
	opts.apply(q)
	switch opts.Notes {
	case NotesNone:
		q.Set("conNotas", "False")
	case NotesInline:
		q.Set("esquemaTipo", "cNotas")
	}

	res, err := c.get(ctx, OpXML, q)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(res.Body)) == 0 {
		return nil, ErrNotFound // BCN answers 200 with an empty body
	}
	return res.Body, nil
}

/*
GetLatest lists the most recently published laws. A zero limit is left out, so BCN uses its
default of 10.

Matches the latest norms service: `/bcn/laws/list/latest`
*/
func (c *Client) GetLatest(ctx context.Context, limit int) (*Norms, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("cantidad", strconv.Itoa(limit))
	}

	res, err := c.get(ctx, OpLatest, q)
	if err != nil {
		return nil, err
	}

	var out Norms
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

/*
ListSummaries lists the norms that have a summary, a page at a time.

Matches the summaries service: `/bcn/laws/list/summaries`
*/
func (c *Client) ListSummaries(ctx context.Context, opts SummaryOptions) (*SummaryResults, error) {
	q := url.Values{}
	opts.apply(q)

	res, err := c.get(ctx, OpSummaries, q)
	if err != nil {
		return nil, err
	}

	var out SummaryResults
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	return &out, nil
}

/*
GetSummary returns the summary of one norm. BCN answers 200 with a total of 0 both for a norm
that has no summary and for one that does not exist, so both are ErrNotFound.

Matches the summaries service: `/bcn/laws/{idNorma}/summary`
*/
func (c *Client) GetSummary(ctx context.Context, idNorma int) (*SummaryRow, error) {
	q, err := normParams(idNorma)
	if err != nil {
		return nil, err
	}

	res, err := c.get(ctx, OpSummaries, q)
	if err != nil {
		return nil, err
	}

	var out SummaryResults
	if err := xml.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if out.Total == 0 {
		return nil, ErrNotFound
	}
	if len(out.Rows) == 0 {
		return nil, fmt.Errorf("%w: a total without rows", ErrUnavailable)
	}
	return &out.Rows[0], nil
}

/*
get sends a GET request to one BCN service. Every method shares the same outbound gate, only one
way out.

Adds the key itself, such that callers only have to pass their own params. Errors thrown by
this method carry no detail on purpose, because the API key always travels inside the URL--that'd
leak the key.
*/
func (c *Client) get(ctx context.Context, op Operation, q url.Values) (*httpclient.Response, error) {
	service, ok := c.services[op]
	if !ok {
		return nil, fmt.Errorf("%w: no service for %q", ErrUnavailable, op)
	}
	if c.Key == "" {
		return nil, ErrNoKey
	}
	q.Set("secret", c.Key)
	// Before sending, so a call that fails or times out is counted too.
	if c.onCall != nil {
		c.onCall(ctx)
	}

	res, err := httpclient.Timeout(service.timeout()).Query(q).Get(ctx, c.BaseURL+"/servicio/"+service.Number+"/")
	if err != nil {
		return nil, fmt.Errorf("%w: request failed", ErrUnavailable)
	}
	if res.Status == http.StatusUnauthorized {
		return res, ErrKeyRejected
	}
	if !res.Successful() {
		// The response comes back with the error for the few services that tell "not found" by status.
		return res, fmt.Errorf("%w: status %d", ErrUnavailable, res.Status)
	}
	return res, nil
}

// normParams starts the query of a service that takes an idNorma.
func normParams(idNorma int) (url.Values, error) {
	if idNorma == 0 {
		return nil, ErrNoLawID
	}
	return url.Values{"idNorma": {strconv.Itoa(idNorma)}}, nil
}
