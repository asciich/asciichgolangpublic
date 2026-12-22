package testwebserver

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/archiveutils/tarutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datetime"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httputilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/netutils"
	"github.com/asciich/asciichgolangpublic/pkg/tlsutils/x509utils/genericx509utils"
	"github.com/asciich/asciichgolangpublic/pkg/tlsutils/x509utils/x509options"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"

	_ "embed"
)

//go:embed data/testwebserver_index.html
var testwebserverIndexHtml string

// A simple webserver mostly used for testing.
type TestWebServer struct {
	webServerWaitGroup *sync.WaitGroup
	port               int
	mux                *http.ServeMux
	server             *http.Server
	tlsConfig          *tls.Config
}

func GenerateCertAndKeyForTestWebserver(ctx context.Context) (certAndKeyPair *genericx509utils.X509CertKeyPair, err error) {
	return genericx509utils.CreateSelfSignedCertificate(
		ctx,
		&x509options.X509CreateCertificateOptions{
			Organization:   "localorg",
			CommonName:     "localhost",
			CountryName:    "CH",
			Locality:       "Zurich",
			AdditionalSans: []string{"localhost"},
		},
	)
}

func GetTlsTestWebServer(ctx context.Context, port int) (webServer httputilsinterfaces.Server, err error) {
	ret := NewTestWebServer()

	err = ret.SetPort(port)
	if err != nil {
		return nil, err
	}

	certAndKey, err := GenerateCertAndKeyForTestWebserver(ctx)
	if err != nil {
		return nil, err
	}

	err = ret.SetTlsCertAndKey(ctx, certAndKey)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (t *TestWebServer) GetTlsCert() (cert *x509.Certificate, err error) {
	if t.tlsConfig == nil {
		return
	}

	if len(t.tlsConfig.Certificates) != 1 {
		return
	}

	tlsCert := t.tlsConfig.Certificates[0]

	return genericx509utils.TlsCertToX509Cert(&tlsCert)
}

func GetTestWebServer(port int) (webServer httputilsinterfaces.Server, err error) {
	ret := NewTestWebServer()

	err = ret.SetPort(port)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func GetTestWebServerWithTLS(port int) (webServer httputilsinterfaces.Server, err error) {
	ret := NewTestWebServer()

	err = ret.SetPort(port)
	if err != nil {
		return nil, err
	}

	certAndKey, err := GenerateCertAndKeyForTestWebserver(context.Background())
	if err != nil {
		return nil, err
	}

	err = ret.SetTlsCertAndKey(context.Background(), certAndKey)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func GetRunningTestWebServer(ctx context.Context, port int) (httputilsinterfaces.Server, error) {
	webserver, err := GetTestWebServer(port)
	if err != nil {
		return nil, err
	}

	err = webserver.StartInBackground(ctx)
	if err != nil {
		return nil, err
	}

	return webserver, nil
}

func NewTestWebServer() (t *TestWebServer) {
	return new(TestWebServer)
}

func (t *TestWebServer) GetMux() (mux *http.ServeMux, err error) {
	if t.mux == nil {
		return nil, tracederrors.TracedErrorf("mux not set")
	}

	return t.mux, nil
}

func (t *TestWebServer) GetPort() (port int, err error) {
	if t.port <= 0 {
		return -1, tracederrors.TracedError("port not set")
	}

	return t.port, nil
}

func (t *TestWebServer) GetServer() (server *http.Server, err error) {
	if t.server == nil {
		return nil, tracederrors.TracedErrorf("server not set")
	}

	return t.server, nil
}

func (t *TestWebServer) GetWebServerWaitGroup() (webServerWaitGroup *sync.WaitGroup, err error) {
	if t.webServerWaitGroup == nil {
		return nil, tracederrors.TracedErrorf("webServerWaitGroup not set")
	}

	return t.webServerWaitGroup, nil
}

func (t *TestWebServer) SetMux(mux *http.ServeMux) (err error) {
	if mux == nil {
		return tracederrors.TracedErrorf("mux is nil")
	}

	t.mux = mux

	return nil
}

func (t *TestWebServer) SetPort(port int) (err error) {
	if port <= 0 {
		return tracederrors.TracedErrorf("Invalid value '%d' for port", port)
	}

	t.port = port

	return nil
}

func (t *TestWebServer) SetServer(server *http.Server) (err error) {
	if server == nil {
		return tracederrors.TracedErrorf("server is nil")
	}

	t.server = server

	return nil
}

func (t *TestWebServer) SetWebServerWaitGroup(webServerWaitGroup *sync.WaitGroup) (err error) {
	if webServerWaitGroup == nil {
		return tracederrors.TracedErrorf("webServerWaitGroup is nil")
	}

	t.webServerWaitGroup = webServerWaitGroup

	return nil
}

func (t *TestWebServer) StartInBackground(ctx context.Context) (err error) {
	port, err := t.GetPort()
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Start testWebServer in background on port %d started.", port)

	if t.webServerWaitGroup == nil {
		t.webServerWaitGroup = new(sync.WaitGroup)
	} else {
		return tracederrors.TracedError(httpgeneric.ErrWebServerAlreadyRunning)
	}

	t.mux = http.NewServeMux()
	t.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r == nil {
			logging.LogWarn("r is nil")
			http.Error(w, "500 internal server error", http.StatusInternalServerError)
			return
		}

		if r.URL == nil {
			logging.LogWarn("r.URL is nil")
			http.Error(w, "500 internal server error", http.StatusInternalServerError)
			return
		}

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		io.WriteString(w, testwebserverIndexHtml)
	})

	t.mux.HandleFunc("/hello_world.txt", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello world\n")
	})

	t.mux.HandleFunc("/hello_world2.txt", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello world2\n")
	})

	t.mux.HandleFunc("/hello_world.tar", func(w http.ResponseWriter, r *http.Request) {
		tarContent, err := tarutils.CreateTarArchiveFromFileContentStringAndGetAsBytes("hello_world.txt", "hello world\n")
		if err != nil {
			http.Error(w, "500 internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-tar")
		w.Write(tarContent)
	})

	t.mux.HandleFunc("/hello_world.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		tarGzContent, err := tarutils.CreateTarGzArchiveFromFileContentStringAndGetAsBytes("hello_world.txt", "hello world\n")
		if err != nil {
			http.Error(w, "500 internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/gzip")
		w.Write(tarGzContent)
	})

	t.mux.HandleFunc("/example1.yaml", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "---\nhello: world\n")
	})

	t.mux.HandleFunc("/example1.json", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"hello": "world"}`)
	})

	t.mux.HandleFunc("/return_post_payload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		_, err := io.Copy(w, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	basicAuthExample := NewBasicAuthExample()
	t.mux.HandleFunc("/basicauth/index.html", basicAuthExample.IndexHtml)
	t.mux.HandleFunc("/basicauth/credentials.json", basicAuthExample.CredentialsJson)
	t.mux.HandleFunc("/basicauth/protected.txt", basicAuthExample.Protected)
	t.mux.HandleFunc("/basicauth/username", basicAuthExample.GetUsername)
	t.mux.HandleFunc("/basicauth/password", basicAuthExample.GetPassword)

	t.server = &http.Server{
		Addr:      ":" + strconv.Itoa(port),
		Handler:   t.mux,
		TLSConfig: t.tlsConfig,
	}

	// This makes it more robust when frequently started and stopped on the same port like in CI.
	ctxTimeout, cancel := context.WithTimeout(ctx, time.Second*30)
	err = netutils.WaitPortAvailableForListening(ctxTimeout, port)
	cancel() // Release the timeout context resources as soon as the wait is over.
	if err != nil {
		return err
	}

	t.webServerWaitGroup.Add(1)
	go func() {
		defer t.webServerWaitGroup.Done()

		if t.tlsConfig == nil {
			if err := t.server.ListenAndServe(); err != http.ErrServerClosed {
				log.Fatalf("ListenAndServe(): %v", err)
			}
		} else {
			if err := t.server.ListenAndServeTLS("", ""); err != http.ErrServerClosed {
				log.Fatalf("ListenAndServeTLS(): %v", err)
			}
		}
	}()

	// give webserver time to start in the background
	if err := datetime.WaitOrContextDone(ctx, time.Millisecond*200); err != nil {
		return tracederrors.TracedErrorf("Wait until testWebServer port '%d' is opened failed: %w", port, err)
	}

	isAvailable, err := netutils.IsTcpPortAvailableForListening(contextutils.WithSilent(ctx), port)
	if err != nil {
		return err
	}
	if isAvailable {
		return tracederrors.TracedErrorf("Failed to start testWebServer in background. Port '%d' is still open.", port)
	}

	logging.LogInfoByCtxf(ctx, "Start testWebServer in background on port %d finished.", port)

	return nil
}

func (t *TestWebServer) SetTlsCertAndKey(ctx context.Context, certAndKey *genericx509utils.X509CertKeyPair) (err error) {
	if certAndKey == nil {
		return tracederrors.TracedErrorNil("certAndKey")
	}

	err = certAndKey.CheckKeyMatchingCertificate()
	if err != nil {
		return err
	}

	tlsCert := tls.Certificate{
		Certificate: [][]byte{certAndKey.Cert.Raw},
		PrivateKey:  certAndKey.Key,
	}

	t.tlsConfig = &tls.Config{Certificates: []tls.Certificate{tlsCert}}

	return nil
}

func (t *TestWebServer) Stop(ctx context.Context) (err error) {
	logging.LogInfoByCtx(ctx, "Stop TestWebServer started.")

	if t.webServerWaitGroup == nil {
		logging.LogInfoByCtxf(ctx, "TestWebServer already stopped")
		return nil
	}

	if t.server == nil {
		return tracederrors.TracedError("Unexpected t.server == nil")
	}

	err = t.server.Shutdown(context.TODO())
	if err != nil {
		return tracederrors.TracedErrorf(
			"Shutdown TestWebServer failed: '%w'",
			err,
		)
	}

	t.webServerWaitGroup.Wait()
	t.webServerWaitGroup = nil

	logging.LogInfoByCtx(ctx, "Stop TestWebServer finished.")

	return nil
}

func (t *TestWebServer) GetUrl() (string, error) {
	port, err := t.GetPort()
	if err != nil {
		return "", err
	}

	protocol := "http"
	if t.tlsConfig != nil {
		protocol = "https"
	}

	url := fmt.Sprintf("%s://localhost:%d", protocol, port)

	return url, nil
}
