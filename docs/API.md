# 印刷版材周转服务 API

基础路径：`/api/v1`

## 版材状态

- `available`：可上机，可分配给新工单
- `assigned`：已关联印刷工单，尚未上机
- `in_use`：上机使用中
- `pending_cleaning`：已下机，等待清洗验收
- `pending_scrap`：累计印次达到最大印次，等待报废
- `scrapped`：已报废，不可恢复

## 接口列表

### 1. 登记版材

`POST /api/v1/plates`

请求体：

```json
{
  "code": "P001",
  "max_impressions": 10000
}
```

成功返回 `201 Created` 和版材对象。

### 2. 查询可上机版材

`GET /api/v1/plates/available`

返回：

```json
{
  "items": []
}
```

### 3. 查询单个版材

`GET /api/v1/plates/{id}`

### 4. 关联印刷工单

`POST /api/v1/plates/{id}/assign`

请求体：

```json
{
  "job_id": "JOB-1001"
}
```

只有 `available` 状态的版材可以分配。分配后版材进入 `assigned` 状态，并占用当前工单。

### 5. 上机使用

`POST /api/v1/plates/{id}/start`

请求体：

```json
{
  "job_id": "JOB-1001"
}
```

版材必须处于 `assigned` 状态，且工单号匹配。成功后进入 `in_use` 状态。

### 6. 下机

`POST /api/v1/plates/{id}/finish`

请求体：

```json
{
  "job_id": "JOB-1001",
  "used_impressions": 1200
}
```

`used_impressions` 必须大于等于 0。累计印次只增不减。若累计印次达到或超过最大印次，版材自动进入 `pending_scrap`；否则进入 `pending_cleaning`。

### 7. 清洗验收

`POST /api/v1/plates/{id}/clean`

版材必须处于 `pending_cleaning` 状态。验收合格后若未达到最大印次，版材回到 `available`；若达到最大印次，则进入 `pending_scrap`。

### 8. 报废

`POST /api/v1/plates/{id}/scrap`

允许 `available`、`pending_cleaning`、`pending_scrap` 状态报废。报废后进入 `scrapped`，不可恢复使用。

## 错误响应

错误统一返回 JSON：

```json
{
  "error": "错误信息"
}
```

常见状态码：

- `400`：请求参数不合法
- `404`：版材不存在
- `409`：版材状态冲突或工单冲突
- `405`：方法不允许
- `500`：内部错误
