package main

// s09repro — a one-shot local reproduction of the Windows smoke's page
// chain: the REAL loopback + router + proxy + a fake upstream shaped like
// the smoke's (the driver pages + the report endpoint + the ics endpoint),
// with the token'd base URL printed for the browser harness. NOT shipped
// (a debugging tool for the S09 CI failure; delete after the diagnosis).

import (
        "fmt"
        "io"
        "net/http"
        "net/http/httptest"
        "net/url"
        "os"
        "os/signal"
        "syscall"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/auth"
        "hibana/desktop/internal/loopback"
        "hibana/desktop/internal/router"
        "hibana/desktop/internal/ui"
)


var driverJSLoaded string

func fakeUpstream(w http.ResponseWriter, r *http.Request) {
        switch r.URL.Path {
        case "/_smoke/driver.js":
                w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
                w.Header().Set("Cache-Control", "no-store")
                _, _ = io.WriteString(w, driverJSLoaded)
        case "/_smoke/report":
                b, _ := io.ReadAll(r.Body)
                fmt.Printf("[upstream] REPORT %s\n", b)
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"ok":true}`))
        case "/_smoke/ics-timing":
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"firstFlushAt":1,"secondWriteAt":2}`))
        case "/dashboard.html":
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>/dashboard.html</title></head><body data-marker=\"g1-dashboard-marker\"><h1>/dashboard.html</h1><script src=\"/_smoke/driver.js\"></script></body></html>"))
        default:
                w.WriteHeader(http.StatusNotFound)
                _, _ = w.Write([]byte(`{"error":"not_found"}`))
        }
}

func main() {
        if d, err := os.ReadFile("/tmp/driver.js"); err == nil {
                driverJSLoaded = string(d)
        }
        up := httptest.NewServer(http.HandlerFunc(fakeUpstream))
        defer up.Close()

        client, err := api.New(up.URL)
        if err != nil {
                panic(err)
        }
        bridge := ui.New(client, "test", "testref")
        bridge.SetSessionStore(&auth.MemStore{})
        bridge.SetAuthed(nil, false)

        lb, err := loopback.Listen()
        if err != nil {
                panic(err)
        }
        lbURL, _ := url.Parse(lb.BaseURL())
        rt, err := router.New(router.Options{
                Client:   client,
                Loopback: lbURL,
                Prefs:    func() (string, string) { return "claude-dark", "en" },
        })
        if err != nil {
                panic(err)
        }
        root, _ := os.Getwd()
        lb.Mount(os.DirFS(root+"/frontend/dist"), rt)
        if err := lb.Start(); err != nil {
                panic(err)
        }
        fmt.Println("REPRO_LOOPBACK=" + lb.BaseURL())
        fmt.Println("REPRO_UPSTREAM=" + up.URL)

        sig := make(chan os.Signal, 1)
        signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
        <-sig
        _ = lb.Close()
}
