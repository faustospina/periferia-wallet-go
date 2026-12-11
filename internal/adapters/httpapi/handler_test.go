package httpapi

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"periferia/internal/adapters/memory"
	"periferia/internal/application"
)

func newTestServer() *httptest.Server {
	store := memory.NewStore()
	return httptest.NewServer(NewHandler(
		application.NewCreateAccount(store),
		application.NewGetAccount(store),
		application.NewTransferFunds(store),
	))
}

func TestTransferSuccess(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	from := createAccount(t, server, `{"owner":"Ana","initial_balance":1000}`)
	to := createAccount(t, server, `{"owner":"Luis","initial_balance":0}`)

	response := doJSON(t, http.MethodPost, server.URL+"/transfers", `{"from_account_id":"`+from.ID+`","to_account_id":"`+to.ID+`","amount":250}`)
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", response.StatusCode)
	}
	if got := accountBalance(t, server, from.ID); got != 750 {
		t.Fatalf("source balance = %d, want 750", got)
	}
	if got := accountBalance(t, server, to.ID); got != 250 {
		t.Fatalf("destination balance = %d, want 250", got)
	}
}

func TestInsufficientFundsLeavesBalancesUnchanged(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	from := createAccount(t, server, `{"owner":"Ana","initial_balance":100}`)
	to := createAccount(t, server, `{"owner":"Luis","initial_balance":50}`)

	response := doJSON(t, http.MethodPost, server.URL+"/transfers", `{"from_account_id":"`+from.ID+`","to_account_id":"`+to.ID+`","amount":101}`)
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", response.StatusCode)
	}
	if got := accountBalance(t, server, from.ID); got != 100 {
		t.Fatalf("source balance = %d, want 100", got)
	}
	if got := accountBalance(t, server, to.ID); got != 50 {
		t.Fatalf("destination balance = %d, want 50", got)
	}
}

func TestConcurrentTransfersPreserveTotal(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	from := createAccount(t, server, `{"owner":"Ana","initial_balance":1000}`)
	to := createAccount(t, server, `{"owner":"Luis","initial_balance":0}`)

	var wg sync.WaitGroup
	type transferResult struct {
		status int
		err    error
	}
	results := make(chan transferResult, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			request, err := http.NewRequest(http.MethodPost, server.URL+"/transfers", strings.NewReader(`{"from_account_id":"`+from.ID+`","to_account_id":"`+to.ID+`","amount":100}`))
			if err != nil {
				results <- transferResult{err: err}
				return
			}
			request.Header.Set("Content-Type", "application/json")
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				results <- transferResult{err: err}
				return
			}
			defer response.Body.Close()
			results <- transferResult{status: response.StatusCode}
		}()
	}
	wg.Wait()
	close(results)
	successes, failures := 0, 0
	for result := range results {
		if result.err != nil {
			t.Error(result.err)
			continue
		}
		switch result.status {
		case http.StatusCreated:
			successes++
		case http.StatusUnprocessableEntity:
			failures++
		default:
			t.Errorf("unexpected status %d", result.status)
		}
	}
	if successes != 10 || failures != 10 {
		t.Fatalf("successes=%d failures=%d, want 10/10", successes, failures)
	}
	if got := accountBalance(t, server, from.ID); got != 0 {
		t.Fatalf("source balance = %d, want 0", got)
	}
	if got := accountBalance(t, server, to.ID); got != 1000 {
		t.Fatalf("destination balance = %d, want 1000", got)
	}
}

func TestTransferOverflowLeavesBalancesUnchanged(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	from := createAccount(t, server, `{"owner":"Ana","initial_balance":1}`)
	to := createAccount(t, server, `{"owner":"Luis","initial_balance":`+"9223372036854775807"+`}`)

	response := doJSON(t, http.MethodPost, server.URL+"/transfers", `{"from_account_id":"`+from.ID+`","to_account_id":"`+to.ID+`","amount":1}`)
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.StatusCode)
	}
	if got := accountBalance(t, server, from.ID); got != 1 {
		t.Fatalf("source balance = %d, want 1", got)
	}
	if got := accountBalance(t, server, to.ID); got != math.MaxInt64 {
		t.Fatalf("destination balance = %d, want %d", got, int64(math.MaxInt64))
	}
}

func TestOppositeConcurrentTransfersPreserveTotal(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	first := createAccount(t, server, `{"owner":"Ana","initial_balance":1000}`)
	second := createAccount(t, server, `{"owner":"Luis","initial_balance":1000}`)

	type transferResult struct {
		status int
		err    error
	}
	results := make(chan transferResult, 20)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		for _, transfer := range [][2]string{{first.ID, second.ID}, {second.ID, first.ID}} {
			fromID, toID := transfer[0], transfer[1]
			wg.Add(1)
			go func() {
				defer wg.Done()
				request, err := http.NewRequest(
					http.MethodPost,
					server.URL+"/transfers",
					strings.NewReader(`{"from_account_id":"`+fromID+`","to_account_id":"`+toID+`","amount":100}`),
				)
				if err != nil {
					results <- transferResult{err: err}
					return
				}
				request.Header.Set("Content-Type", "application/json")
				response, err := http.DefaultClient.Do(request)
				if err != nil {
					results <- transferResult{err: err}
					return
				}
				defer response.Body.Close()
				results <- transferResult{status: response.StatusCode}
			}()
		}
	}
	wg.Wait()
	close(results)

	for result := range results {
		if result.err != nil {
			t.Error(result.err)
			continue
		}
		if result.status != http.StatusCreated {
			t.Errorf("status = %d, want 201", result.status)
		}
	}
	firstBalance := accountBalance(t, server, first.ID)
	secondBalance := accountBalance(t, server, second.ID)
	if firstBalance < 0 || secondBalance < 0 {
		t.Fatalf("negative balance: first=%d second=%d", firstBalance, secondBalance)
	}
	if firstBalance+secondBalance != 2000 {
		t.Fatalf("total = %d, want 2000", firstBalance+secondBalance)
	}
}

func TestInvalidAndUnknownRequests(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	invalidJSON := doJSON(t, http.MethodPost, server.URL+"/accounts", `{`)
	defer invalidJSON.Body.Close()
	if invalidJSON.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid JSON status = %d, want 400", invalidJSON.StatusCode)
	}
	missing := doJSON(t, http.MethodGet, server.URL+"/accounts/unknown", "")
	defer missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		t.Fatalf("missing account status = %d, want 404", missing.StatusCode)
	}
}

func TestUnknownAccountsInTransferReturnNotFound(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	account := createAccount(t, server, `{"owner":"Ana","initial_balance":100}`)

	for _, body := range []string{
		`{"from_account_id":"unknown","to_account_id":"` + account.ID + `","amount":1}`,
		`{"from_account_id":"` + account.ID + `","to_account_id":"unknown","amount":1}`,
	} {
		response := doJSON(t, http.MethodPost, server.URL+"/transfers", body)
		if response.StatusCode != http.StatusNotFound {
			response.Body.Close()
			t.Fatalf("transfer status = %d, want 404", response.StatusCode)
		}
		response.Body.Close()
	}
}

func TestUnknownRoutesAndMethodsReturnJSON(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	tests := []struct {
		method string
		path   string
		status int
		allow  string
	}{
		{method: http.MethodGet, path: "/accounts", status: http.StatusMethodNotAllowed, allow: http.MethodPost},
		{method: http.MethodGet, path: "/transfers", status: http.StatusMethodNotAllowed, allow: http.MethodPost},
		{method: http.MethodPost, path: "/accounts/unknown", status: http.StatusMethodNotAllowed, allow: http.MethodGet},
		{method: http.MethodGet, path: "/unknown", status: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			response := doJSON(t, test.method, server.URL+test.path, "")
			defer response.Body.Close()
			if response.StatusCode != test.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, test.status)
			}
			if response.Header.Get("Allow") != test.allow {
				t.Fatalf("Allow = %q, want %q", response.Header.Get("Allow"), test.allow)
			}
			if !strings.HasPrefix(response.Header.Get("Content-Type"), "application/json") {
				t.Fatalf("Content-Type = %q, want application/json", response.Header.Get("Content-Type"))
			}
			var body errorResponse
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Error == "" {
				t.Fatal("error response must include a message")
			}
		})
	}
}

type testAccount struct {
	ID string `json:"id"`
}

func createAccount(t *testing.T, server *httptest.Server, body string) testAccount {
	t.Helper()
	response := doJSON(t, http.MethodPost, server.URL+"/accounts", body)
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create account status = %d", response.StatusCode)
	}
	var account testAccount
	if err := json.NewDecoder(response.Body).Decode(&account); err != nil {
		t.Fatal(err)
	}
	return account
}

func accountBalance(t *testing.T, server *httptest.Server, id string) int64 {
	t.Helper()
	response := doJSON(t, http.MethodGet, server.URL+"/accounts/"+id, "")
	defer response.Body.Close()
	var account struct {
		Balance int64 `json:"balance"`
	}
	if err := json.NewDecoder(response.Body).Decode(&account); err != nil {
		t.Fatal(err)
	}
	return account.Balance
}

func doJSON(t *testing.T, method, url, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	return response
}
