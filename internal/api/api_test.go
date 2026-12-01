package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/inthepocket/home-garden-case/internal/api"
	"github.com/inthepocket/home-garden-case/internal/database"
	"github.com/inthepocket/home-garden-case/internal/repository"
	"github.com/inthepocket/home-garden-case/internal/service"
)

func newAPI(t *testing.T) humatest.TestAPI {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, err := database.Open("file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DROP TABLE IF EXISTS plant; DROP TABLE IF EXISTS garden; DROP TABLE IF EXISTS "user"; DROP TABLE IF EXISTS schema_migrations`)
		_ = db.Close()
	})
	if err := database.Migrate(context.Background(), db, log); err != nil {
		t.Fatal(err)
	}
	gardens := repository.NewGardenRepository(db)
	_, testAPI := humatest.New(t, api.NewConfig(3000))
	api.Register(testAPI, api.Services{
		Users:   service.NewUserService(repository.NewUserRepository(db)),
		Gardens: service.NewGardenService(gardens),
		Plants:  service.NewPlantService(repository.NewPlantRepository(db), gardens),
	}, log)
	return testAPI
}

type resp struct {
	Code int
	Raw  string
	JSON map[string]any
}

func do(t *testing.T, testAPI humatest.TestAPI, method, path string, body any) resp {
	t.Helper()
	args := []any{}
	if body != nil {
		args = append(args, body)
	}
	recorder := testAPI.Do(method, path, args...)
	out := resp{Code: recorder.Code, Raw: recorder.Body.String()}
	_ = json.Unmarshal(recorder.Body.Bytes(), &out.JSON)
	return out
}

func wantStatus(t *testing.T, response resp, code int) {
	t.Helper()
	if response.Code != code {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, code, response.Raw)
	}
}

func wantError(t *testing.T, response resp, code int, title string) {
	t.Helper()
	wantStatus(t, response, code)
	if response.JSON["error"] != title {
		t.Fatalf("error = %v, want %q; body=%s", response.JSON["error"], title, response.Raw)
	}
	details, ok := response.JSON["details"].([]any)
	if !ok || len(details) == 0 {
		t.Fatalf("details must be non-empty array; body=%s", response.Raw)
	}
	for _, detail := range details {
		if _, ok := detail.(string); !ok {
			t.Fatalf("details must be strings; body=%s", response.Raw)
		}
	}
	if len(response.JSON) != 2 {
		t.Fatalf("error body must only have error+details; body=%s", response.Raw)
	}
}

func createGarden(t *testing.T, testAPI humatest.TestAPI, area float64) int {
	t.Helper()
	response := do(t, testAPI, "POST", "/gardens", map[string]any{"gardenName": "G", "totalSurfaceArea": area})
	wantStatus(t, response, 201)
	return int(response.JSON["gardenId"].(float64))
}

func plantBody(gardenID int, area float64) map[string]any {
	return map[string]any{
		"plantName": "Tomato", "species": "Solanum", "plantType": "vegetable",
		"plantationDate": "2024-05-01T10:00:00Z", "surfaceAreaRequired": area,
		"idealHumidityLevel": 60, "gardenId": gardenID,
	}
}

func TestUserCRUD(t *testing.T) {
	testAPI := newAPI(t)
	response := do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "Jane@Example.COM", "firstName": " Jane ", "age": 30})
	wantStatus(t, response, 201)
	if response.JSON["emailAddress"] != "jane@example.com" || response.JSON["firstName"] != "Jane" || response.JSON["lastName"] != nil {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	if _, ok := response.JSON["lastName"]; !ok {
		t.Fatalf("lastName should be present as null: %s", response.Raw)
	}
	id := int(response.JSON["userId"].(float64))
	resourcePath := "/users/" + itoa(id)

	wantStatus(t, do(t, testAPI, "GET", resourcePath, nil), 200)
	wantStatus(t, do(t, testAPI, "GET", "/users/email/JANE@example.com", nil), 200)
	response = do(t, testAPI, "GET", "/users", nil)
	wantStatus(t, response, 200)
	response = do(t, testAPI, "PUT", resourcePath, map[string]any{"emailAddress": "jane2@example.com", "lastName": "Doe"})
	wantStatus(t, response, 200)
	if response.JSON["lastName"] != "Doe" || response.JSON["emailAddress"] != "jane2@example.com" {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	response = do(t, testAPI, "DELETE", resourcePath, nil)
	wantStatus(t, response, 204)
	if response.Raw != "" {
		t.Fatalf("204 must be empty, got %q", response.Raw)
	}
	wantError(t, do(t, testAPI, "GET", resourcePath, nil), 404, "Not found error")
	wantError(t, do(t, testAPI, "GET", "/users/email/nobody@example.com", nil), 404, "Not found error")
}

func TestUserErrors(t *testing.T) {
	testAPI := newAPI(t)
	for _, id := range []string{"0", "abc", "-1"} {
		wantError(t, do(t, testAPI, "GET", "/users/"+id, nil), 400, "Validation error")
		wantError(t, do(t, testAPI, "DELETE", "/users/"+id, nil), 400, "Validation error")
	}
	wantError(t, do(t, testAPI, "GET", "/users/email/not-an-email", nil), 400, "Validation error")
	wantError(t, do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "nope"}), 400, "Validation error")
	wantError(t, do(t, testAPI, "POST", "/users", map[string]any{"firstName": "x"}), 400, "Validation error")
	wantError(t, do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "a@body.co", "age": 0}), 400, "Validation error")
	wantError(t, do(t, testAPI, "PUT", "/users/999", map[string]any{"emailAddress": "a@body.co"}), 404, "Not found error")
	wantError(t, do(t, testAPI, "DELETE", "/users/999", nil), 404, "Not found error")
}

func TestUserDuplicateEmail(t *testing.T) {
	testAPI := newAPI(t)
	wantStatus(t, do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "dup@example.com"}), 201)
	wantError(t, do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "DUP@Example.com"}), 409, "Conflict error")

	response := do(t, testAPI, "POST", "/users", map[string]any{"emailAddress": "other@example.com"})
	wantStatus(t, response, 201)
	id := itoa(int(response.JSON["userId"].(float64)))
	wantError(t, do(t, testAPI, "PUT", "/users/"+id, map[string]any{"emailAddress": "Dup@example.com"}), 409, "Conflict error")
	wantStatus(t, do(t, testAPI, "PUT", "/users/"+id, map[string]any{"emailAddress": "OTHER@example.com"}), 200)
}

func TestGardenCRUD(t *testing.T) {
	testAPI := newAPI(t)
	response := do(t, testAPI, "POST", "/gardens", map[string]any{
		"gardenName": "  Backyard ", "totalSurfaceArea": 10, "latitude": 51.0, "longitude": 4.4,
	})
	wantStatus(t, response, 201)
	if response.JSON["gardenName"] != "Backyard" || response.JSON["locationDescription"] != nil {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	id := itoa(int(response.JSON["gardenId"].(float64)))
	resourcePath := "/gardens/" + id
	wantStatus(t, do(t, testAPI, "GET", resourcePath, nil), 200)
	wantStatus(t, do(t, testAPI, "GET", "/gardens", nil), 200)
	response = do(t, testAPI, "PUT", resourcePath, map[string]any{"gardenName": "Front", "totalSurfaceArea": 20})
	wantStatus(t, response, 200)
	if response.JSON["gardenName"] != "Front" || response.JSON["latitude"] != nil {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	wantStatus(t, do(t, testAPI, "DELETE", resourcePath, nil), 204)
	wantError(t, do(t, testAPI, "GET", resourcePath, nil), 404, "Not found error")
}

func TestGardenErrors(t *testing.T) {
	testAPI := newAPI(t)
	for _, id := range []string{"0", "abc"} {
		wantError(t, do(t, testAPI, "GET", "/gardens/"+id, nil), 400, "Validation error")
	}
	wantError(t, do(t, testAPI, "GET", "/gardens/999", nil), 404, "Not found error")
	wantError(t, do(t, testAPI, "DELETE", "/gardens/999", nil), 404, "Not found error")
	wantError(t, do(t, testAPI, "PUT", "/gardens/999", map[string]any{"gardenName": "x", "totalSurfaceArea": 1}), 404, "Not found error")

	bad := []map[string]any{
		{"gardenName": "x", "totalSurfaceArea": 1, "latitude": 10},
		{"gardenName": "x", "totalSurfaceArea": 1, "longitude": 10},
		{"gardenName": "x", "totalSurfaceArea": 1, "latitude": 91, "longitude": 1},
		{"gardenName": "x", "totalSurfaceArea": 1, "latitude": 1, "longitude": 181},
		{"gardenName": "x", "totalSurfaceArea": -1},
		{"gardenName": "   ", "totalSurfaceArea": 1},
		{"gardenName": "", "totalSurfaceArea": 1},
		{"totalSurfaceArea": 1},
	}
	for _, body := range bad {
		wantError(t, do(t, testAPI, "POST", "/gardens", body), 400, "Validation error")
	}
}

func TestPlantCRUD(t *testing.T) {
	testAPI := newAPI(t)
	gid := createGarden(t, testAPI, 10)
	response := do(t, testAPI, "POST", "/plants", plantBody(gid, 4))
	wantStatus(t, response, 201)
	if response.JSON["plantType"] != "vegetable" || response.JSON["gardenId"] != float64(gid) {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	pid := itoa(int(response.JSON["plantId"].(float64)))
	resourcePath := "/plants/" + pid
	wantStatus(t, do(t, testAPI, "GET", resourcePath, nil), 200)

	response = do(t, testAPI, "GET", "/plants/garden/"+itoa(gid), nil)
	wantStatus(t, response, 200)

	// gardenId optional on update
	body := plantBody(gid, 5)
	delete(body, "gardenId")
	body["plantName"] = "Cherry"
	response = do(t, testAPI, "PUT", resourcePath, body)
	wantStatus(t, response, 200)
	if response.JSON["plantName"] != "Cherry" || response.JSON["gardenId"] != float64(gid) {
		t.Fatalf("unexpected body %s", response.Raw)
	}
	wantStatus(t, do(t, testAPI, "DELETE", resourcePath, nil), 204)
	wantError(t, do(t, testAPI, "GET", resourcePath, nil), 404, "Not found error")
}

func TestPlantErrors(t *testing.T) {
	testAPI := newAPI(t)
	gid := createGarden(t, testAPI, 10)
	for _, id := range []string{"0", "abc"} {
		wantError(t, do(t, testAPI, "GET", "/plants/"+id, nil), 400, "Validation error")
		wantError(t, do(t, testAPI, "GET", "/plants/garden/"+id, nil), 400, "Validation error")
	}
	wantError(t, do(t, testAPI, "GET", "/plants/999", nil), 404, "Not found error")
	// kept from the original: missing garden when listing is a 400
	wantError(t, do(t, testAPI, "GET", "/plants/garden/999", nil), 400, "Validation error")
	wantError(t, do(t, testAPI, "POST", "/plants", plantBody(999, 1)), 404, "Not found error")

	mut := func(key string, value any) map[string]any {
		body := plantBody(gid, 1)
		body[key] = value
		return body
	}
	for _, body := range []map[string]any{
		mut("idealHumidityLevel", 150), mut("idealHumidityLevel", -1), mut("plantType", "tree"),
		mut("surfaceAreaRequired", -1), mut("gardenId", 0), mut("plantationDate", "yesterday"),
		mut("plantName", ""),
	} {
		wantError(t, do(t, testAPI, "POST", "/plants", body), 400, "Validation error")
	}
}

func TestPlantSurfaceArea(t *testing.T) {
	testAPI := newAPI(t)
	gid := createGarden(t, testAPI, 10)
	wantStatus(t, do(t, testAPI, "POST", "/plants", plantBody(gid, 6)), 201)

	response := do(t, testAPI, "POST", "/plants", plantBody(gid, 5))
	wantError(t, response, 400, "Validation error")
	want := "Cannot add plant: total surface area required (11m²) would exceed garden's total surface area (10m²)"
	if details := response.JSON["details"].([]any); details[0] != want {
		t.Fatalf("details = %v, want %q", details, want)
	}

	response = do(t, testAPI, "POST", "/plants", plantBody(gid, 4))
	wantStatus(t, response, 201)
	pid := itoa(int(response.JSON["plantId"].(float64)))

	// growing beyond capacity fails, staying within it (excluding itself) works
	wantError(t, do(t, testAPI, "PUT", "/plants/"+pid, plantBody(gid, 4.5)), 400, "Validation error")
	wantStatus(t, do(t, testAPI, "PUT", "/plants/"+pid, plantBody(gid, 4)), 200)

	// moving to a missing garden is a validation error; to a full garden too
	wantError(t, do(t, testAPI, "PUT", "/plants/"+pid, plantBody(999, 1)), 400, "Validation error")
	small := createGarden(t, testAPI, 1)
	wantError(t, do(t, testAPI, "PUT", "/plants/"+pid, plantBody(small, 4)), 400, "Validation error")
	wantError(t, do(t, testAPI, "PUT", "/plants/999", plantBody(gid, 1)), 404, "Not found error")
}

func TestGardenDeleteCascadesToPlants(t *testing.T) {
	testAPI := newAPI(t)
	gid := createGarden(t, testAPI, 10)
	response := do(t, testAPI, "POST", "/plants", plantBody(gid, 1))
	wantStatus(t, response, 201)
	pid := itoa(int(response.JSON["plantId"].(float64)))
	wantStatus(t, do(t, testAPI, "DELETE", "/gardens/"+itoa(gid), nil), 204)
	wantError(t, do(t, testAPI, "GET", "/plants/"+pid, nil), 404, "Not found error")
}

func TestInvalidJSONBody(t *testing.T) {
	testAPI := newAPI(t)
	recorder := testAPI.Do("POST", "/users", "Content-Type: application/json", strings.NewReader("{nope"))
	response := resp{Code: recorder.Code, Raw: recorder.Body.String()}
	_ = json.Unmarshal(recorder.Body.Bytes(), &response.JSON)
	wantError(t, response, 400, "Validation error")
}

func TestDocs(t *testing.T) {
	testAPI := newAPI(t)
	recorder := testAPI.Get("/openapi.json")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "ITP Home Garden API") {
		t.Fatalf("openapi: %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"details"`) {
		t.Fatal("error schema not documented")
	}
	if recorder := testAPI.Get("/docs"); recorder.Code != http.StatusOK {
		t.Fatalf("docs: %d", recorder.Code)
	}
}

func itoa(number int) string {
	encoded, _ := json.Marshal(number)
	return string(encoded)
}
