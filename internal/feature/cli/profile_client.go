package cli

import (
	"bytes"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// profileAPI returns a client for the /local/profile endpoints: the running
// daemon when it answers, otherwise an in-process daemon router over the
// local store (so profile control works without a daemon). done releases
// the store; direct reports which path was taken.
func profileAPI(cmd *cobra.Command) (c *api.ClientWithResponses, done func(), direct bool, err error) {
	addr, err := daemonAddr(cmd)
	if err != nil {
		return nil, nil, false, err
	}
	if daemonUp(cmd.Context(), addr) {
		c, err = api.NewClientWithResponses("http://" + addr + opclient.APIPrefix)
		return c, func() {}, false, err
	}
	l, err := openLocal(cmd)
	if err != nil {
		return nil, nil, true, err
	}
	srv := daemon.NewServer(daemon.Deps{Store: l.st, Keychain: l.kc, Version: buildinfo.Version})
	c, err = api.NewClientWithResponses("http://goose.local"+opclient.APIPrefix,
		api.WithHTTPClient(handlerDoer{h: srv.Router()}))
	if err != nil {
		l.close()
		return nil, nil, true, err
	}
	return c, l.close, true, nil
}

// handlerDoer serves requests in-process through an http.Handler.
type handlerDoer struct{ h http.Handler }

// Do implements api.HttpRequestDoer.
func (d handlerDoer) Do(req *http.Request) (*http.Response, error) {
	w := &memWriter{header: http.Header{}, code: http.StatusOK}
	d.h.ServeHTTP(w, req)
	return &http.Response{
		StatusCode: w.code, Status: http.StatusText(w.code), Header: w.header,
		Body: nopCloser{bytes.NewReader(w.body.Bytes())}, Request: req, ContentLength: int64(w.body.Len()),
	}, nil
}

type memWriter struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (m *memWriter) Header() http.Header         { return m.header }
func (m *memWriter) WriteHeader(code int)        { m.code = code }
func (m *memWriter) Write(b []byte) (int, error) { return m.body.Write(b) }

type nopCloser struct{ *bytes.Reader }

func (nopCloser) Close() error { return nil }
