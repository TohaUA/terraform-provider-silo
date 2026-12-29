package silo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/minio/madmin-go/v4"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func TestServerConfigKVMutationsSerializeSameEndpoint(t *testing.T) {
	const secretKey = "secretkey"

	var inFlight atomic.Int32
	var maxInFlight atomic.Int32

	trackInFlight := func() {
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
		inFlight.Add(-1)
	}

	responses := map[string]string{
		"ilm":          "ilm transition_workers=100 expiration_workers=100",
		"identity_tls": "identity_tls skip_verify=off comment=",
		"region":       "region name=us-east-1",
		"drive":        "drive max_timeout=30s",
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/get-config-kv"):
			key := r.URL.Query().Get("key")
			body, ok := responses[key]
			if !ok {
				t.Errorf("unexpected get-config-kv key %q", key)
				w.WriteHeader(http.StatusNotFound)
				return
			}
			enc, err := madmin.EncryptData(secretKey, []byte(body))
			if err != nil {
				t.Errorf("encrypting get-config-kv response for %q: %v", key, err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write(enc); err != nil {
				t.Errorf("writing get-config-kv response for %q: %v", key, err)
			}
		case strings.HasSuffix(r.URL.Path, "/set-config-kv"), strings.HasSuffix(r.URL.Path, "/del-config-kv"):
			trackInFlight()
			w.Header().Set(madmin.ConfigAppliedHeader, madmin.ConfigAppliedTrue)
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	admin, err := madmin.NewWithOptions(strings.TrimPrefix(srv.URL, "http://"), &madmin.Options{
		Creds: credentials.NewStaticV4("accesskey", secretKey, ""),
	})
	if err != nil {
		t.Fatalf("creating admin client: %v", err)
	}

	meta := &S3MinioClient{S3Admin: admin, S3Endpoint: srv.URL}

	ilmRes := resourceMinioServerConfigILM()
	dILM := schema.TestResourceDataRaw(t, ilmRes.Schema, map[string]interface{}{
		"transition_workers": 100,
		"expiration_workers": 100,
	})

	tlsRes := resourceMinioIAMIdpTLS()
	dTLS := schema.TestResourceDataRaw(t, tlsRes.Schema, map[string]interface{}{
		"skip_verify": false,
		"comment":     "",
	})

	cfgRes := resourceMinioConfig()
	dCfg := schema.TestResourceDataRaw(t, cfgRes.Schema, map[string]interface{}{
		"key":   "region",
		"value": "name=us-east-1",
	})

	driveRes := resourceMinioServerConfigDrive()
	dDrive := schema.TestResourceDataRaw(t, driveRes.Schema, map[string]interface{}{
		"max_timeout": "30s",
	})
	dDrive.SetId("drive")

	diagsList := make([]diag.Diagnostics, 4)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		<-start
		diagsList[0] = ilmRes.CreateContext(context.Background(), dILM, meta)
	}()
	go func() {
		defer wg.Done()
		<-start
		diagsList[1] = tlsRes.CreateContext(context.Background(), dTLS, meta)
	}()
	go func() {
		defer wg.Done()
		<-start
		diagsList[2] = cfgRes.CreateContext(context.Background(), dCfg, meta)
	}()
	go func() {
		defer wg.Done()
		<-start
		diagsList[3] = driveRes.DeleteContext(context.Background(), dDrive, meta)
	}()

	close(start)
	wg.Wait()

	names := []string{"ilm create", "identity_tls create", "minio_config create", "drive delete"}
	for i, diags := range diagsList {
		if diags.HasError() {
			t.Fatalf("%s failed: %v", names[i], diags)
		}
	}
	if got := maxInFlight.Load(); got != 1 {
		t.Fatalf("max concurrent config-kv mutations on same endpoint = %d, want 1", got)
	}
}

func TestServerConfigKVMutationsOverlapDistinctEndpoints(t *testing.T) {
	const secretKey = "secretkey"

	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	var arrived atomic.Int32
	bothInFlight := make(chan struct{})

	responses := map[string]string{
		"ilm":          "ilm transition_workers=100 expiration_workers=100",
		"identity_tls": "identity_tls skip_verify=off comment=",
	}

	newStub := func() *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/get-config-kv"):
				key := r.URL.Query().Get("key")
				body, ok := responses[key]
				if !ok {
					t.Errorf("unexpected get-config-kv key %q", key)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				enc, err := madmin.EncryptData(secretKey, []byte(body))
				if err != nil {
					t.Errorf("encrypting get-config-kv response for %q: %v", key, err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write(enc); err != nil {
					t.Errorf("writing get-config-kv response for %q: %v", key, err)
				}
			case strings.HasSuffix(r.URL.Path, "/set-config-kv"):
				cur := inFlight.Add(1)
				defer inFlight.Add(-1)
				for {
					prev := maxInFlight.Load()
					if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
						break
					}
				}
				if arrived.Add(1) == 2 {
					close(bothInFlight)
				}
				select {
				case <-bothInFlight:
				case <-time.After(2 * time.Second):
					t.Errorf("timed out waiting for concurrent set-config-kv mutations on distinct endpoints")
				}
				w.Header().Set(madmin.ConfigAppliedHeader, madmin.ConfigAppliedTrue)
				w.WriteHeader(http.StatusOK)
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				http.NotFound(w, r)
			}
		}))
	}

	srvA := newStub()
	defer srvA.Close()
	srvB := newStub()
	defer srvB.Close()

	adminA, err := madmin.NewWithOptions(strings.TrimPrefix(srvA.URL, "http://"), &madmin.Options{
		Creds: credentials.NewStaticV4("accesskey", secretKey, ""),
	})
	if err != nil {
		t.Fatalf("creating admin client A: %v", err)
	}
	adminB, err := madmin.NewWithOptions(strings.TrimPrefix(srvB.URL, "http://"), &madmin.Options{
		Creds: credentials.NewStaticV4("accesskey", secretKey, ""),
	})
	if err != nil {
		t.Fatalf("creating admin client B: %v", err)
	}

	metaA := &S3MinioClient{S3Admin: adminA, S3Endpoint: srvA.URL}
	metaB := &S3MinioClient{S3Admin: adminB, S3Endpoint: srvB.URL}

	ilmRes := resourceMinioServerConfigILM()
	dILM := schema.TestResourceDataRaw(t, ilmRes.Schema, map[string]interface{}{
		"transition_workers": 100,
		"expiration_workers": 100,
	})

	tlsRes := resourceMinioIAMIdpTLS()
	dTLS := schema.TestResourceDataRaw(t, tlsRes.Schema, map[string]interface{}{
		"skip_verify": false,
		"comment":     "",
	})

	var diagsA, diagsB diag.Diagnostics
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		diagsA = ilmRes.CreateContext(context.Background(), dILM, metaA)
	}()
	go func() {
		defer wg.Done()
		diagsB = tlsRes.CreateContext(context.Background(), dTLS, metaB)
	}()

	wg.Wait()

	if diagsA.HasError() {
		t.Fatalf("endpoint A mutation failed: %v", diagsA)
	}
	if diagsB.HasError() {
		t.Fatalf("endpoint B mutation failed: %v", diagsB)
	}
	if got := maxInFlight.Load(); got < 2 {
		t.Fatalf("max concurrent config-kv mutations across distinct endpoints = %d, want >= 2", got)
	}
}
