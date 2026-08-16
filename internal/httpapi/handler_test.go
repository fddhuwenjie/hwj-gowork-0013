package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"plateturnover/internal/plate"
	"plateturnover/internal/service"
	memory "plateturnover/internal/store"
)

func newTestHandler() http.Handler {
	return NewHandler(service.NewService(memory.NewStore()))
}

func doRequest(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, path, nil)
	} else {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req = httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
	}

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func mustRegister(t *testing.T, h http.Handler, code string, maxImpressions int) plate.Plate {
	t.Helper()

	rr := doRequest(t, h, http.MethodPost, "/api/v1/plates", map[string]any{
		"code":            code,
		"max_impressions": maxImpressions,
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", rr.Code, rr.Body.String())
	}

	var p plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func plateURL(id, action string) string {
	if action == "" {
		return "/api/v1/plates/" + id
	}
	return "/api/v1/plates/" + id + "/" + action
}

func TestWorkOrderOccupationPreventsSecondAssignment(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 1000)

	rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"})
	if rr.Code != http.StatusOK {
		t.Fatalf("first assign status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"})
	if rr.Code != http.StatusConflict {
		t.Fatalf("second assign status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doRequest(t, h, http.MethodGet, plateURL(p.ID, ""), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get plate status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != plate.StatusAssigned || got.CurrentJobID != "JOB-1" {
		t.Fatalf("unexpected plate state: %+v", got)
	}
}

func TestCleaningGateBeforeReassign(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 1000)

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("start status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-1", "used_impressions": 10}); rr.Code != http.StatusOK {
		t.Fatalf("finish status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"})
	if rr.Code != http.StatusConflict {
		t.Fatalf("assign before cleaning status = %d, body = %s", rr.Code, rr.Body.String())
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusOK {
		t.Fatalf("clean status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"}); rr.Code != http.StatusOK {
		t.Fatalf("assign after cleaning status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestCumulativeImpressionsNeverDecrease(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 1000)

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("start status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-1", "used_impressions": 100}); rr.Code != http.StatusOK {
		t.Fatalf("first finish status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusOK {
		t.Fatalf("clean status = %d, body = %s", rr.Code, rr.Body.String())
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"}); rr.Code != http.StatusOK {
		t.Fatalf("second assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-2"}); rr.Code != http.StatusOK {
		t.Fatalf("second start status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-2", "used_impressions": -1})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("negative impressions status = %d, body = %s", rr.Code, rr.Body.String())
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-2", "used_impressions": 5}); rr.Code != http.StatusOK {
		t.Fatalf("second finish status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doRequest(t, h, http.MethodGet, plateURL(p.ID, ""), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get plate status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalImpressions != 105 {
		t.Fatalf("total impressions = %d, want 105", got.TotalImpressions)
	}
}

func TestScrapAfterMaxImpressionsAndNoRecovery(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 10)

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("start status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-1", "used_impressions": 10})
	if rr.Code != http.StatusOK {
		t.Fatalf("finish status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var finished plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &finished); err != nil {
		t.Fatal(err)
	}
	if finished.Status != plate.StatusPendingScrap {
		t.Fatalf("status after max impressions = %s, want pending_scrap", finished.Status)
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusConflict {
		t.Fatalf("clean pending scrap status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doRequest(t, h, http.MethodPost, plateURL(p.ID, "scrap"), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("scrap status = %d, body = %s", rr.Code, rr.Body.String())
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"}); rr.Code != http.StatusConflict {
		t.Fatalf("assign scrapped plate status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusConflict {
		t.Fatalf("clean scrapped plate status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr = doRequest(t, h, http.MethodGet, plateURL(p.ID, ""), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get plate status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != plate.StatusScrapped || got.CurrentJobID != "" {
		t.Fatalf("scrapped plate state invalid: %+v", got)
	}
}

// TestFinishUseAtExactMaxImpressions verifies the boundary condition: when the
// cumulative print count exactly reaches the maximum, the plate must go straight
// to pending_scrap rather than pending_cleaning.
func TestFinishUseAtExactMaxImpressions(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 100)

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("start status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-1", "used_impressions": 100})
	if rr.Code != http.StatusOK {
		t.Fatalf("finish status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var finished plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &finished); err != nil {
		t.Fatal(err)
	}
	if finished.TotalImpressions != 100 {
		t.Fatalf("total impressions = %d, want 100", finished.TotalImpressions)
	}
	if finished.Status != plate.StatusPendingScrap {
		t.Fatalf("status at exact max = %s, want pending_scrap", finished.Status)
	}

	// A plate that has reached the scrap threshold cannot re-enter the cleaning flow.
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusConflict {
		t.Fatalf("clean pending scrap status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

// TestFinishUseBelowMaxStillCirculatesThroughCleaning verifies that when the
// cumulative print count stays below the maximum, the plate can still continue
// circulating through the cleaning flow and be reassigned.
func TestFinishUseBelowMaxStillCirculatesThroughCleaning(t *testing.T) {
	h := newTestHandler()
	p := mustRegister(t, h, "P001", 100)

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "start"), map[string]string{"job_id": "JOB-1"}); rr.Code != http.StatusOK {
		t.Fatalf("start status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "finish"), map[string]any{"job_id": "JOB-1", "used_impressions": 99}); rr.Code != http.StatusOK {
		t.Fatalf("finish status = %d, body = %s", rr.Code, rr.Body.String())
	}

	rr := doRequest(t, h, http.MethodGet, plateURL(p.ID, ""), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get plate status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var finished plate.Plate
	if err := json.Unmarshal(rr.Body.Bytes(), &finished); err != nil {
		t.Fatal(err)
	}
	if finished.Status != plate.StatusPendingCleaning {
		t.Fatalf("status below max = %s, want pending_cleaning", finished.Status)
	}

	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "clean"), nil); rr.Code != http.StatusOK {
		t.Fatalf("clean status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := doRequest(t, h, http.MethodPost, plateURL(p.ID, "assign"), map[string]string{"job_id": "JOB-2"}); rr.Code != http.StatusOK {
		t.Fatalf("reassign after cleaning status = %d, body = %s", rr.Code, rr.Body.String())
	}
}
