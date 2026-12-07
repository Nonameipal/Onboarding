// Package activeone — клиент к ActiveOne (auth-service) для данных сотрудников.
// Запросы идут от имени сервиса с заголовком X-Service-Key.
package activeone

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

const serviceKeyHeader = "X-Service-Key"

type employeeResponse struct {
	ID        int64   `json:"id"`
	Login     string  `json:"login"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Email     string  `json:"email"`
	Phone     *string `json:"phone"`
	Role      string  `json:"role"`
	IsActive  bool    `json:"isActive"`
	Position  *struct {
		Title string `json:"title"`
	} `json:"position"`
	Department *struct {
		Name string `json:"name"`
	} `json:"department"`
}

type employeeListResponse struct {
	Items []employeeResponse `json:"items"`
	Total int64              `json:"total"`
}

type Client struct {
	baseURL    string
	serviceKey string
	http       *http.Client
}

func NewClient(baseURL, serviceKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		serviceKey: serviceKey,
		http:       &http.Client{Timeout: 10 * time.Second},
	}
}

// GetEmployee — сотрудник ActiveOne по ID.
func (c *Client) GetEmployee(ctx context.Context, id int64) (*domain.DirectoryEmployee, error) {
	var resp employeeResponse
	if err := c.get(ctx, "/auth/employees/"+strconv.FormatInt(id, 10), &resp); err != nil {
		return nil, err
	}
	e := toDomain(resp)
	return &e, nil
}

// Search ищет сотрудников по имени, фамилии или логину (GET /auth/employees?search=).
// Деактивированных ActiveOne при поиске не возвращает.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]domain.DirectoryEmployee, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	params := url.Values{}
	params.Set("page", "1")
	if q := strings.TrimSpace(query); q != "" {
		params.Set("search", q)
	}

	var resp employeeListResponse
	if err := c.get(ctx, "/auth/employees?"+params.Encode(), &resp); err != nil {
		return nil, err
	}

	result := make([]domain.DirectoryEmployee, 0, len(resp.Items))
	for _, item := range resp.Items {
		if !item.IsActive {
			continue
		}
		result = append(result, toDomain(item))
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

// AddRole выдаёт сотруднику роль в сервисе onboarding. Повторная выдача ничего не меняет.
func (c *Client) AddRole(ctx context.Context, aoEmployeeID int64, role string) error {
	body, err := json.Marshal(map[string]string{"role": role})
	if err != nil {
		return err
	}
	resp, err := c.do(ctx, http.MethodPost, rolesPath(aoEmployeeID), bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		return nil
	}
	return statusError(resp)
}

// RemoveRole снимает роль в сервисе onboarding. Если роли уже нет (404) — это успех.
func (c *Client) RemoveRole(ctx context.Context, aoEmployeeID int64, role string) error {
	resp, err := c.do(ctx, http.MethodDelete, rolesPath(aoEmployeeID)+"/"+url.PathEscape(role), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent, http.StatusNotFound:
		return nil
	}
	return statusError(resp)
}

func rolesPath(aoEmployeeID int64) string {
	return "/auth/employees/" + strconv.FormatInt(aoEmployeeID, 10) + "/roles/" + domain.ServiceName
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.serviceKey != "" {
		req.Header.Set(serviceKeyHeader, c.serviceKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errs.ErrActiveOneUnavailable, err)
	}
	return resp, nil
}

func statusError(resp *http.Response) error {
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("%w: ActiveOne отклонил ключ сервиса (код %d)", errs.ErrActiveOneUnavailable, resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("%w: код %d: %s", errs.ErrActiveOneUnavailable, resp.StatusCode, strings.TrimSpace(string(body)))
}

func (c *Client) get(ctx context.Context, path string, target any) error {
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return errs.ErrAOEmployeeNotFound
	default:
		return statusError(resp)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("%w: некорректный ответ: %v", errs.ErrActiveOneUnavailable, err)
	}
	return nil
}

func toDomain(r employeeResponse) domain.DirectoryEmployee {
	e := domain.DirectoryEmployee{
		ID:       r.ID,
		Login:    r.Login,
		FullName: strings.TrimSpace(r.LastName + " " + r.FirstName),
		Email:    r.Email,
		Role:     r.Role,
		IsActive: r.IsActive,
	}
	if e.FullName == "" {
		e.FullName = r.Login
	}
	if r.Phone != nil {
		e.Phone = *r.Phone
	}
	if r.Position != nil {
		e.Position = r.Position.Title
	}
	if r.Department != nil {
		e.Department = r.Department.Name
	}
	return e
}
