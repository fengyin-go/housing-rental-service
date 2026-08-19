package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rental/internal/config"
	"rental/internal/service"
	"rental/internal/store"
	"rental/pkg/logger"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(store.NewMemoryStore(), log, cfg)
	srv := NewServer(svc, log, cfg)
	return httptest.NewServer(srv.Routes())
}

func doJSON(t *testing.T, method, url, body string) (*http.Response, map[string]interface{}) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var decoded map[string]interface{}
	_ = json.Unmarshal(raw, &decoded)
	return resp, decoded
}

func TestPropertyHandlerFlow(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 创建
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}
	propertyID := body["data"].(map[string]interface{})["id"].(string)
	if propertyID == "" {
		t.Fatal("expected property id")
	}

	// 查询列表
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/properties", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	if body["data"].(map[string]interface{})["pagination"].(map[string]interface{})["total"].(float64) != 1 {
		t.Fatal("expected total 1")
	}

	// 查询单个
	resp, _ = doJSON(t, http.MethodGet, ts.URL+"/api/properties/"+propertyID, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d", resp.StatusCode)
	}

	// 404
	resp, _ = doJSON(t, http.MethodGet, ts.URL+"/api/properties/missing", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get missing status = %d, want 404", resp.StatusCode)
	}

	// 校验失败
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"","address":"x","area":80,"monthly_rent":300000}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid create status = %d, want 400", resp.StatusCode)
	}
}

func TestFullRentFlowHandler(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 房源 + 租客
	_, pb := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	propertyID := pb["data"].(map[string]interface{})["id"].(string)

	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)

	// 合同
	_, cb := doJSON(t, http.MethodPost, ts.URL+"/api/contracts",
		`{"property_id":"`+propertyID+`","tenant_id":"`+tenantID+`","start_date":"2026-08-01","end_date":"2027-07-31","monthly_rent":300000,"deposit":300000}`)
	contractID := cb["data"].(map[string]interface{})["id"].(string)

	// 激活
	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/contracts/"+contractID+"/activate", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("activate status = %d", resp.StatusCode)
	}

	// 生成账单
	_, bb := doJSON(t, http.MethodPost, ts.URL+"/api/bills",
		`{"contract_id":"`+contractID+`","period":"2026-08"}`)
	billID := bb["data"].(map[string]interface{})["id"].(string)

	// 缴费
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/bills/"+billID+"/pay", `{"method":"transfer"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pay status = %d", resp.StatusCode)
	}

	// 缴费记录
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/payments", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("payments status = %d", resp.StatusCode)
	}
	if body["data"].(map[string]interface{})["pagination"].(map[string]interface{})["total"].(float64) != 1 {
		t.Fatal("expected 1 payment")
	}

	// 收入统计
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/stats/revenue?period=2026-08", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("revenue status = %d", resp.StatusCode)
	}
	if body["data"].(map[string]interface{})["paid_amount"].(float64) != 300000 {
		t.Fatal("expected paid_amount 300000")
	}
}

func TestRepairHandlerFlow(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	_, pb := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	propertyID := pb["data"].(map[string]interface{})["id"].(string)

	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)

	_, rb := doJSON(t, http.MethodPost, ts.URL+"/api/repairs",
		`{"property_id":"`+propertyID+`","tenant_id":"`+tenantID+`","title":"水管漏水"}`)
	repairID := rb["data"].(map[string]interface{})["id"].(string)

	// 非法流转 pending -> resolved
	resp, _ := doJSON(t, http.MethodPatch, ts.URL+"/api/repairs/"+repairID+"/status", `{"status":"resolved"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid transition status = %d, want 400", resp.StatusCode)
	}

	// pending -> processing
	resp, _ = doJSON(t, http.MethodPatch, ts.URL+"/api/repairs/"+repairID+"/status", `{"status":"processing"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("processing status = %d", resp.StatusCode)
	}
}

func TestBatchAndExportHandler(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 批量创建租客
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/tenants/batch",
		`{"tenants":[{"name":"张三","phone":"13800000001","id_card":"110101199001011234"},{"name":"李四","phone":"13800000002","id_card":"110101199002021234"}]}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch status = %d", resp.StatusCode)
	}
	items := body["data"].([]interface{})
	if len(items) != 2 {
		t.Fatalf("batch items = %d, want 2", len(items))
	}

	// 批量含非法数据（部分成功）
	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/tenants/batch",
		`{"tenants":[{"name":"王五","phone":"13800000003","id_card":"110101199003031234"},{"name":"","phone":"bad","id_card":"1"}]}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch partial status = %d", resp.StatusCode)
	}
	items = body["data"].([]interface{})
	first := items[0].(map[string]interface{})
	second := items[1].(map[string]interface{})
	if first["success"] != true || second["success"] != false {
		t.Fatalf("expected partial success, got %v / %v", first["success"], second["success"])
	}

	// 导出
	resp, _ = doJSON(t, http.MethodGet, ts.URL+"/api/export", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export status = %d", resp.StatusCode)
	}
}

func TestMalformedJSON(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/properties", strings.NewReader("{bad json"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed json status = %d, want 400", resp.StatusCode)
	}
}

func TestTenantHandlerErrors(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 电话非法 → 400
	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"abc","id_card":"123456789"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid phone status = %d, want 400", resp.StatusCode)
	}

	// 查询不存在的租客 → 404
	resp, _ = doJSON(t, http.MethodGet, ts.URL+"/api/tenants/missing", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing tenant status = %d, want 404", resp.StatusCode)
	}

	// 空列表
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/tenants", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	if body["data"].(map[string]interface{})["pagination"].(map[string]interface{})["total"].(float64) != 0 {
		t.Fatal("expected total 0")
	}
}

func TestContractHandlerErrors(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 引用不存在的房源 → 404
	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)

	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/contracts",
		`{"property_id":"missing","tenant_id":"`+tenantID+`","start_date":"2026-08-01","end_date":"2027-07-31","monthly_rent":300000}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing property contract status = %d, want 404", resp.StatusCode)
	}

	// 激活不存在的合同 → 404
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/contracts/missing/activate", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("activate missing status = %d, want 404", resp.StatusCode)
	}
}

func TestBillHandlerErrors(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	// 未激活合同生成账单 → 400
	_, pb := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	propertyID := pb["data"].(map[string]interface{})["id"].(string)
	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)
	_, cb := doJSON(t, http.MethodPost, ts.URL+"/api/contracts",
		`{"property_id":"`+propertyID+`","tenant_id":"`+tenantID+`","start_date":"2026-08-01","end_date":"2027-07-31","monthly_rent":300000}`)
	contractID := cb["data"].(map[string]interface{})["id"].(string)

	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/bills",
		`{"contract_id":"`+contractID+`","period":"2026-08"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("draft contract bill status = %d, want 400", resp.StatusCode)
	}
}

func TestExpiringContractsHandler(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	_, pb := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	propertyID := pb["data"].(map[string]interface{})["id"].(string)
	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)
	_, cb := doJSON(t, http.MethodPost, ts.URL+"/api/contracts",
		`{"property_id":"`+propertyID+`","tenant_id":"`+tenantID+`","start_date":"2026-08-01","end_date":"2026-08-20","monthly_rent":300000}`)
	contractID := cb["data"].(map[string]interface{})["id"].(string)

	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/contracts/"+contractID+"/activate", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("activate status = %d", resp.StatusCode)
	}

	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/stats/expiring-contracts?days=30", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expiring status = %d", resp.StatusCode)
	}
	list := body["data"].([]interface{})
	if len(list) != 1 {
		t.Fatalf("expiring len = %d, want 1", len(list))
	}
}

func TestTenantBillSummaryHandler(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()

	_, pb := doJSON(t, http.MethodPost, ts.URL+"/api/properties",
		`{"title":"阳光小区 101","address":"幸福路 1 号","area":80,"monthly_rent":300000}`)
	propertyID := pb["data"].(map[string]interface{})["id"].(string)
	_, tb := doJSON(t, http.MethodPost, ts.URL+"/api/tenants",
		`{"name":"张三","phone":"13800000001","id_card":"110101199001011234"}`)
	tenantID := tb["data"].(map[string]interface{})["id"].(string)
	_, cb := doJSON(t, http.MethodPost, ts.URL+"/api/contracts",
		`{"property_id":"`+propertyID+`","tenant_id":"`+tenantID+`","start_date":"2026-08-01","end_date":"2027-07-31","monthly_rent":300000}`)
	contractID := cb["data"].(map[string]interface{})["id"].(string)
	doJSON(t, http.MethodPost, ts.URL+"/api/contracts/"+contractID+"/activate", "")
	_, bb := doJSON(t, http.MethodPost, ts.URL+"/api/bills",
		`{"contract_id":"`+contractID+`","period":"2026-08"}`)
	billID := bb["data"].(map[string]interface{})["id"].(string)
	doJSON(t, http.MethodPost, ts.URL+"/api/bills/"+billID+"/pay", `{"method":"cash"}`)

	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/tenants/"+tenantID+"/bill-summary", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bill-summary status = %d", resp.StatusCode)
	}
	summary := body["data"].(map[string]interface{})
	if summary["total"].(float64) != 1 || summary["paid_count"].(float64) != 1 {
		t.Fatalf("summary = %+v", summary)
	}

	// 缴费方式统计
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/stats/payments", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("payment stats status = %d", resp.StatusCode)
	}
	stats := body["data"].([]interface{})
	if len(stats) != 1 {
		t.Fatalf("payment stats len = %d, want 1", len(stats))
	}
}
