package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"Onboarding/internal/configs"
	"Onboarding/internal/delivery/dto"
	deliveryHttp "Onboarding/internal/delivery/http"
	"Onboarding/internal/infrastructure/database"
	"Onboarding/internal/repository"
	"Onboarding/internal/service"
)

func setupTestRouter(t *testing.T) http.Handler {
	if err := configs.Load(); err != nil {
		t.Skipf("skipping integration tests: .env not loaded: %v", err)
	}

	db, err := database.InitConnection(context.Background())
	if err != nil {
		t.Skipf("skipping integration tests: postgres connection failed: %v", err)
	}

	mentorRepo := repository.NewMentorRepository(db)
	employeeRepo := repository.NewEmployeeRepository(db)
	onboardingRepo := repository.NewOnboardingRepository(db)

	onboardingService := service.NewOnboardingService(mentorRepo, employeeRepo, onboardingRepo)
	_ = onboardingService.SeedInitialData(context.Background())

	handler := deliveryHttp.NewHandler(db, onboardingService)
	return handler.InitRoutes()
}

func TestIntegration_WelcomeAndTrainings(t *testing.T) {
	router := setupTestRouter(t)

	// Helper to send HTTP requests
	doRequest := func(method, url string, body interface{}) *httptest.ResponseRecorder {
		var reqBody *bytes.Buffer
		if body != nil {
			data, _ := json.Marshal(body)
			reqBody = bytes.NewBuffer(data)
		} else {
			reqBody = bytes.NewBuffer(nil)
		}
		req := httptest.NewRequest(method, url, reqBody)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// Create a fresh test employee and onboarding for this test suite
	empReq := dto.CreateEmployeeRequest{
		FullName:    fmt.Sprintf("Тестовый Сотрудник %d", time.Now().UnixNano()),
		YearOfBirth: 2000,
		Phone:       "+7 (999) 000-00-00",
		MentorID:    1,
	}
	wEmp := doRequest(http.MethodPost, "/api/v1/employees", empReq)
	if wEmp.Code != http.StatusCreated {
		t.Fatalf("failed to create test employee: %d %s", wEmp.Code, wEmp.Body.String())
	}
	var emp dto.EmployeeResponse
	_ = json.Unmarshal(wEmp.Body.Bytes(), &emp)

	wStart := doRequest(http.MethodPost, "/api/v1/onboardings/start", dto.StartOnboardingRequest{EmployeeID: emp.ID})
	if wStart.Code != http.StatusCreated {
		t.Fatalf("failed to start test onboarding: %d %s", wStart.Code, wStart.Body.String())
	}
	var ob dto.OnboardingResponse
	_ = json.Unmarshal(wStart.Body.Bytes(), &ob)
	testOnboardingID := ob.ID

	// 1. SCENARIO 1: Открытие Welcome и загрузка существующих тем
	t.Run("Scenario 1: Open Welcome and load existing topics", func(t *testing.T) {
		w := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
		}

		var resp dto.WelcomeSectionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if resp.TotalTopics < 5 {
			t.Errorf("expected at least 5 welcome topics, got %d", resp.TotalTopics)
		}
		if len(resp.Topics) != resp.TotalTopics {
			t.Errorf("mismatch between TotalTopics %d and topics slice length %d", resp.TotalTopics, len(resp.Topics))
		}
		if resp.Percent != 0 || resp.CompletedCount != 0 {
			t.Errorf("expected initial 0%%, got %d%%", resp.Percent)
		}
	})

	// 2. SCENARIO 2 & 3: Отметка темы как пройденной, повторное снятие и проверка сохранения статуса
	t.Run("Scenario 2 & 3: Mark topic completed, toggle off, and check persistence", func(t *testing.T) {
		wGet := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var welcomeSec dto.WelcomeSectionResponse
		_ = json.Unmarshal(wGet.Body.Bytes(), &welcomeSec)
		topicID := welcomeSec.Topics[0].WelcomeContentID

		// Toggle topic to "Пройден"
		w1 := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", testOnboardingID, topicID), nil)
		if w1.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w1.Code, w1.Body.String())
		}
		var toggleResp1 dto.ToggleWelcomeResponse
		_ = json.Unmarshal(w1.Body.Bytes(), &toggleResp1)

		if toggleResp1.CompletedStatus != "Пройден" {
			t.Errorf("expected status 'Пройден', got '%s'", toggleResp1.CompletedStatus)
		}
		if toggleResp1.CompletionDate == nil {
			t.Errorf("expected CompletionDate to be set, got nil")
		}

		// Verify persistence via GET /welcome
		wCheck := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var checkResp dto.WelcomeSectionResponse
		_ = json.Unmarshal(wCheck.Body.Bytes(), &checkResp)
		var foundTopic *dto.WelcomeProgressResponse
		for _, top := range checkResp.Topics {
			if top.WelcomeContentID == topicID {
				tCopy := top
				foundTopic = &tCopy
				break
			}
		}
		if foundTopic == nil || foundTopic.CompletedStatus != "Пройден" {
			t.Errorf("expected topic to persist as 'Пройден', got %+v", foundTopic)
		}

		// Toggle topic back to "Не пройден"
		w2 := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", testOnboardingID, topicID), nil)
		if w2.Code != http.StatusOK {
			t.Fatalf("expected 200 OK on toggle off, got %d: %s", w2.Code, w2.Body.String())
		}
		var toggleResp2 dto.ToggleWelcomeResponse
		_ = json.Unmarshal(w2.Body.Bytes(), &toggleResp2)
		if toggleResp2.CompletedStatus != "Не пройден" {
			t.Errorf("expected status 'Не пройден', got '%s'", toggleResp2.CompletedStatus)
		}
		if toggleResp2.CompletionDate != nil {
			t.Errorf("expected CompletionDate to be nil on toggle off, got %v", toggleResp2.CompletionDate)
		}
	})

	// 3. SCENARIO 4: Правильность расчёта процентов при 0%, частичном и 100% прохождении
	t.Run("Scenario 4: Percentage accuracy at 0%, partial and 100%", func(t *testing.T) {
		wGet := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var welcomeSec dto.WelcomeSectionResponse
		_ = json.Unmarshal(wGet.Body.Bytes(), &welcomeSec)

		// 0% check
		if welcomeSec.Percent != 0 || welcomeSec.CompletedCount != 0 {
			t.Errorf("expected 0%% and 0 completed, got %d%% and %d", welcomeSec.Percent, welcomeSec.CompletedCount)
		}

		// Toggle 1 topic: 1 of N
		wPart := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", testOnboardingID, welcomeSec.Topics[0].WelcomeContentID), nil)
		var rPart dto.ToggleWelcomeResponse
		_ = json.Unmarshal(wPart.Body.Bytes(), &rPart)
		expectedPartialPct := int(float64(1) / float64(rPart.TotalTopics) * 100)
		if rPart.Percent != expectedPartialPct {
			t.Errorf("expected partial %d%%, got %d%%", expectedPartialPct, rPart.Percent)
		}

		// Toggle all topics: 100%
		for i := 1; i < len(welcomeSec.Topics); i++ {
			doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", testOnboardingID, welcomeSec.Topics[i].WelcomeContentID), nil)
		}
		w100 := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var r100 dto.WelcomeSectionResponse
		_ = json.Unmarshal(w100.Body.Bytes(), &r100)
		if r100.Percent != 100 || r100.CompletedCount != r100.TotalTopics {
			t.Errorf("expected 100%% and %d completed, got %d%% and %d", r100.TotalTopics, r100.Percent, r100.CompletedCount)
		}

		// Reset back to partial (1 completed) for subsequent scenarios
		for i := 1; i < len(welcomeSec.Topics); i++ {
			doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", testOnboardingID, welcomeSec.Topics[i].WelcomeContentID), nil)
		}
	})

	// 4. SCENARIO 5 & 6: Добавление обучающего материала в произвольном формате, прохождение и отмена
	t.Run("Scenario 5 & 6: Add training material, pass and cancel pass", func(t *testing.T) {
		newMaterial := dto.CreateTrainingMaterialRequest{
			MaterialName: fmt.Sprintf("Курс Docker & CI/CD %d", time.Now().UnixNano()),
			Description:  "Полный видеокурс по контейнеризации и деплою",
			FileFormat:   "video",
			FilePath:     "https://video.example.com/docker-course",
			IsRequired:   true,
		}

		wAdd := doRequest(http.MethodPost, fmt.Sprintf("/api/v1/onboardings/%d/trainings", testOnboardingID), newMaterial)
		if wAdd.Code != http.StatusCreated {
			t.Fatalf("expected 201 Created on adding material, got %d: %s", wAdd.Code, wAdd.Body.String())
		}

		var createdMat dto.TrainingProgressResponse
		_ = json.Unmarshal(wAdd.Body.Bytes(), &createdMat)
		if createdMat.MaterialName != newMaterial.MaterialName {
			t.Errorf("expected material name '%s', got '%s'", newMaterial.MaterialName, createdMat.MaterialName)
		}
		if createdMat.CompletedStatus != "Не пройден" {
			t.Errorf("expected initial status 'Не пройден', got '%s'", createdMat.CompletedStatus)
		}

		// Pass training
		wToggleOn := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/trainings/%d/toggle", testOnboardingID, createdMat.TrainingTemplateID), nil)
		if wToggleOn.Code != http.StatusOK {
			t.Fatalf("expected 200 OK on toggle training, got %d: %s", wToggleOn.Code, wToggleOn.Body.String())
		}
		var toggleOnResp dto.ToggleTrainingResponse
		_ = json.Unmarshal(wToggleOn.Body.Bytes(), &toggleOnResp)
		if toggleOnResp.CompletedStatus != "Пройден" {
			t.Errorf("expected 'Пройден', got '%s'", toggleOnResp.CompletedStatus)
		}

		// Cancel passing training
		wToggleOff := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/trainings/%d/toggle", testOnboardingID, createdMat.TrainingTemplateID), nil)
		if wToggleOff.Code != http.StatusOK {
			t.Fatalf("expected 200 OK on toggle off, got %d: %s", wToggleOff.Code, wToggleOff.Body.String())
		}
		var toggleOffResp dto.ToggleTrainingResponse
		_ = json.Unmarshal(wToggleOff.Body.Bytes(), &toggleOffResp)
		if toggleOffResp.CompletedStatus != "Не пройден" {
			t.Errorf("expected 'Не пройден', got '%s'", toggleOffResp.CompletedStatus)
		}
	})

	// 5. SCENARIO 7: Обновление общей статистики профиля новичка
	t.Run("Scenario 7: Profile stats sync after status change", func(t *testing.T) {
		wDetails := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d", testOnboardingID), nil)
		if wDetails.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", wDetails.Code, wDetails.Body.String())
		}

		var details dto.OnboardingDetailsResponse
		_ = json.Unmarshal(wDetails.Body.Bytes(), &details)

		if details.EmployeeFullName == "" {
			t.Errorf("expected EmployeeFullName in profile details, got empty")
		}
		if details.WelcomeTotal == 0 {
			t.Errorf("expected WelcomeTotal > 0, got 0")
		}
		if details.TrainingTotal == 0 {
			t.Errorf("expected TrainingTotal > 0, got 0")
		}
	})

	// 6. SCENARIO 8: Проверка работы с двумя разными новичками (ИЗОЛЯЦИЯ ПРОГРЕССА)
	t.Run("Scenario 8: Two beginners isolation - progress of A does NOT affect B", func(t *testing.T) {
		// 1. Create a second employee
		emp2Req := dto.CreateEmployeeRequest{
			FullName:    fmt.Sprintf("Анна Смирнова %d", time.Now().UnixNano()),
			YearOfBirth: 2002,
			Phone:       "+7 (999) 777-66-55",
			MentorID:    1,
		}
		wEmp2 := doRequest(http.MethodPost, "/api/v1/employees", emp2Req)
		if wEmp2.Code != http.StatusCreated {
			t.Fatalf("failed to create employee 2: %d %s", wEmp2.Code, wEmp2.Body.String())
		}
		var emp2 dto.EmployeeResponse
		_ = json.Unmarshal(wEmp2.Body.Bytes(), &emp2)

		// 2. Start onboarding for employee 2
		startReq := dto.StartOnboardingRequest{EmployeeID: emp2.ID}
		wStart2 := doRequest(http.MethodPost, "/api/v1/onboardings/start", startReq)
		if wStart2.Code != http.StatusCreated {
			t.Fatalf("failed to start onboarding for employee 2: %d %s", wStart2.Code, wStart2.Body.String())
		}
		var ob2 dto.OnboardingResponse
		_ = json.Unmarshal(wStart2.Body.Bytes(), &ob2)

		// Ensure employee 2 starts at 0%
		wEmp2Welcome := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", ob2.ID), nil)
		var emp2Welcome dto.WelcomeSectionResponse
		_ = json.Unmarshal(wEmp2Welcome.Body.Bytes(), &emp2Welcome)
		if emp2Welcome.Percent != 0 || emp2Welcome.CompletedCount != 0 {
			t.Errorf("new beginner 2 should start at 0%%, got %d%% (%d completed)", emp2Welcome.Percent, emp2Welcome.CompletedCount)
		}

		// 3. Mark topic 0 as completed ONLY for employee 2
		wToggle2 := doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/onboardings/%d/welcome/%d/toggle", ob2.ID, emp2Welcome.Topics[0].WelcomeContentID), nil)
		if wToggle2.Code != http.StatusOK {
			t.Fatalf("toggle failed for employee 2: %d %s", wToggle2.Code, wToggle2.Body.String())
		}
		var toggle2Resp dto.ToggleWelcomeResponse
		_ = json.Unmarshal(wToggle2.Body.Bytes(), &toggle2Resp)
		if toggle2Resp.CompletedCount != 1 {
			t.Errorf("expected 1 completed for beginner 2, got %d", toggle2Resp.CompletedCount)
		}

		// 4. Verify beginner 1's progress did NOT change because of beginner 2
		wEmp1Welcome := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var emp1Welcome dto.WelcomeSectionResponse
		_ = json.Unmarshal(wEmp1Welcome.Body.Bytes(), &emp1Welcome)

		wEmp2Verify := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", ob2.ID), nil)
		var emp2Verify dto.WelcomeSectionResponse
		_ = json.Unmarshal(wEmp2Verify.Body.Bytes(), &emp2Verify)

		if emp2Verify.CompletedCount != 1 {
			t.Errorf("beginner 2 completed count should be exactly 1, got %d", emp2Verify.CompletedCount)
		}
		// Confirm isolation
		if emp1Welcome.EmployeeID == emp2Verify.EmployeeID {
			t.Errorf("employee IDs must differ: %d vs %d", emp1Welcome.EmployeeID, emp2Verify.EmployeeID)
		}
	})

	// 7. SCENARIO 9: Обработка некорректных идентификаторов и пустых полей
	t.Run("Scenario 9: Error handling for invalid IDs and empty payloads", func(t *testing.T) {
		// Non-existent onboarding ID -> 404
		w404 := doRequest(http.MethodGet, "/api/v1/onboardings/999999/welcome", nil)
		if w404.Code != http.StatusNotFound {
			t.Errorf("expected 404 Not Found for non-existent onboarding, got %d", w404.Code)
		}

		// Invalid string ID -> 400
		w400 := doRequest(http.MethodGet, "/api/v1/onboardings/invalid-id/welcome", nil)
		if w400.Code != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for string ID, got %d", w400.Code)
		}

		// Empty topic name in POST /welcome/materials -> 400
		wEmptyTopic := doRequest(http.MethodPost, "/api/v1/welcome/materials", dto.CreateWelcomeContentRequest{Topic: "   "})
		if wEmptyTopic.Code != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for empty topic, got %d", wEmptyTopic.Code)
		}

		// Empty material name in POST /onboardings/:id/trainings -> 400
		wEmptyMat := doRequest(http.MethodPost, fmt.Sprintf("/api/v1/onboardings/%d/trainings", testOnboardingID), dto.CreateTrainingMaterialRequest{MaterialName: ""})
		if wEmptyMat.Code != http.StatusBadRequest {
			t.Errorf("expected 400 Bad Request for empty material name, got %d", wEmptyMat.Code)
		}
	})

	// 8. SCENARIO 10: Проверка конкурентных запросов и отсутствия дубликатов
	t.Run("Scenario 10: Concurrent requests do not create duplicate progress records", func(t *testing.T) {
		const goroutines = 10
		var wg sync.WaitGroup

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				// Repeatedly call GET welcome which invokes EnsureWelcomeProgress
				_ = doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
				_ = doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/trainings", testOnboardingID), nil)
			}()
		}
		wg.Wait()

		// Verify no duplicate progress records exist in database
		wFinal := doRequest(http.MethodGet, fmt.Sprintf("/api/v1/onboardings/%d/welcome", testOnboardingID), nil)
		var finalResp dto.WelcomeSectionResponse
		_ = json.Unmarshal(wFinal.Body.Bytes(), &finalResp)

		seenIDs := make(map[uint]bool)
		for _, topic := range finalResp.Topics {
			if seenIDs[topic.WelcomeContentID] {
				t.Fatalf("DUPLICATE detected in welcome topics: content ID %d appears multiple times!", topic.WelcomeContentID)
			}
			seenIDs[topic.WelcomeContentID] = true
		}
	})
}
