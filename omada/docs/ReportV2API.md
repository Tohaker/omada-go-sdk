# ReportV2API

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddTabNetworkReport**](ReportV2API.md#addtabnetworkreport) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/tab | Add new tab 
[**DeleteTabNetworkReport**](ReportV2API.md#deletetabnetworkreport) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/report/tab/{tabIds} | Batch delete tabs
[**DeleteTabNetworkReportV2**](ReportV2API.md#deletetabnetworkreportv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/tabs/batch-delete | Batch delete tabs V2
[**EmailReportScheduleV2**](ReportV2API.md#emailreportschedulev2) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/report/export-schedule-email | Export report for scheduler
[**EmailReportScheduleV2ByVersionHeader**](ReportV2API.md#emailreportschedulev2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/export-schedule-email | Export report for scheduler V2
[**ExportLaterEmailV2**](ReportV2API.md#exportlateremailv2) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/report/export-later-email | Export report once later
[**ExportLaterEmailV2ByVersionHeader**](ReportV2API.md#exportlateremailv2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/export-later-email | Export report once later V2
[**ExportNowEmailV2**](ReportV2API.md#exportnowemailv2) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/report/export-now-email | Export report now for email
[**ExportNowEmailV2ByVersionHeader**](ReportV2API.md#exportnowemailv2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/export-now-email | Export report now for email V2
[**ExportNowLocal**](ReportV2API.md#exportnowlocal) | **Post** /openapi/v2/{omadacId}/files/sites/{siteId}/report/export-now-local | Export report now
[**ExportNowLocalByVersionHeader**](ReportV2API.md#exportnowlocalbyversionheader) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/report/export-now-local | Export report now V2
[**GetAllTabs**](ReportV2API.md#getalltabs) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/report/allTabs | Get report all tabs
[**GetAllTabsList**](ReportV2API.md#getalltabslist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/report/all-tabs | Get report all tabs
[**GetCardsInfo**](ReportV2API.md#getcardsinfo) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/report/cards | Query cards info
[**GetReportMailServerStatus**](ReportV2API.md#getreportmailserverstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/report/mail-server-status | Get report email availability
[**GetScheduleTimeInfoV2**](ReportV2API.md#getscheduletimeinfov2) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/report/export-schedule-email | Get schedule time info
[**GetScheduleTimeInfoV2ByVersionHeader**](ReportV2API.md#getscheduletimeinfov2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/report/export-schedule-email | Get schedule time info V2
[**GetTabById**](ReportV2API.md#gettabbyid) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/report/{tabId} | Get all cards in a tab
[**RecordTabNetworkReport**](ReportV2API.md#recordtabnetworkreport) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/report/reorder | Reorder the tab 
[**UpdateTabNetworkReport**](ReportV2API.md#updatetabnetworkreport) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/report/tab | Update tab



## AddTabNetworkReport

> OperationResponseWithoutResult AddTabNetworkReport(ctx, omadacId, siteId).ReportTab(reportTab).Execute()

Add new tab 



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportTab := *openapiclient.NewReportTab() // ReportTab | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.AddTabNetworkReport(context.Background(), omadacId, siteId).ReportTab(reportTab).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.AddTabNetworkReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddTabNetworkReport`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.AddTabNetworkReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddTabNetworkReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportTab** | [**ReportTab**](ReportTab.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTabNetworkReport

> OperationResponse DeleteTabNetworkReport(ctx, omadacId, siteId, tabIds).Execute()

Batch delete tabs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	tabIds := "tabIds_example" // string | URL-encoded JSON array of tab IDs. Raw value example: [\"6712a0c1e4b0a1b2c3d4e5f6\",\"6712a0c1e4b0a1b2c3d4e5f7\"], encoded example: %5B%226712a0c1e4b0a1b2c3d4e5f6%22%2C%226712a0c1e4b0a1b2c3d4e5f7%22%5D. Comma-separated values without brackets and quotes are not supported.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.DeleteTabNetworkReport(context.Background(), omadacId, siteId, tabIds).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.DeleteTabNetworkReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTabNetworkReport`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.DeleteTabNetworkReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tabIds** | **string** | URL-encoded JSON array of tab IDs. Raw value example: [\&quot;6712a0c1e4b0a1b2c3d4e5f6\&quot;,\&quot;6712a0c1e4b0a1b2c3d4e5f7\&quot;], encoded example: %5B%226712a0c1e4b0a1b2c3d4e5f6%22%2C%226712a0c1e4b0a1b2c3d4e5f7%22%5D. Comma-separated values without brackets and quotes are not supported. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTabNetworkReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTabNetworkReportV2

> OperationResponse DeleteTabNetworkReportV2(ctx, omadacId, siteId).BatchDeleteReportTabs(batchDeleteReportTabs).Execute()

Batch delete tabs V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	batchDeleteReportTabs := *openapiclient.NewBatchDeleteReportTabs([]string{"[\"6712a0c1e4b0a1b2c3d4e5f6\",\"6712a0c1e4b0a1b2c3d4e5f7\"]"}) // BatchDeleteReportTabs | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.DeleteTabNetworkReportV2(context.Background(), omadacId, siteId).BatchDeleteReportTabs(batchDeleteReportTabs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.DeleteTabNetworkReportV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTabNetworkReportV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.DeleteTabNetworkReportV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTabNetworkReportV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteReportTabs** | [**BatchDeleteReportTabs**](BatchDeleteReportTabs.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailReportScheduleV2

> OperationResponse EmailReportScheduleV2(ctx, omadacId, siteId).NetworkReportScheduleVO(networkReportScheduleVO).Execute()

Export report for scheduler



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	networkReportScheduleVO := *openapiclient.NewNetworkReportScheduleVO(false) // NetworkReportScheduleVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.EmailReportScheduleV2(context.Background(), omadacId, siteId).NetworkReportScheduleVO(networkReportScheduleVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.EmailReportScheduleV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailReportScheduleV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.EmailReportScheduleV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEmailReportScheduleV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkReportScheduleVO** | [**NetworkReportScheduleVO**](NetworkReportScheduleVO.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailReportScheduleV2ByVersionHeader

> OperationResponse EmailReportScheduleV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).NetworkReportScheduleVO(networkReportScheduleVO).Execute()

Export report for scheduler V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	networkReportScheduleVO := *openapiclient.NewNetworkReportScheduleVO(false) // NetworkReportScheduleVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.EmailReportScheduleV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).NetworkReportScheduleVO(networkReportScheduleVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.EmailReportScheduleV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailReportScheduleV2ByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.EmailReportScheduleV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEmailReportScheduleV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **networkReportScheduleVO** | [**NetworkReportScheduleVO**](NetworkReportScheduleVO.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportLaterEmailV2

> OperationResponse ExportLaterEmailV2(ctx, omadacId, siteId).NetworkReportScheduleLaterVO(networkReportScheduleLaterVO).Execute()

Export report once later



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	networkReportScheduleLaterVO := *openapiclient.NewNetworkReportScheduleLaterVO([]string{"EmailList_example"}, false, int32(123), int32(123), int64(123)) // NetworkReportScheduleLaterVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportLaterEmailV2(context.Background(), omadacId, siteId).NetworkReportScheduleLaterVO(networkReportScheduleLaterVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportLaterEmailV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportLaterEmailV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportLaterEmailV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportLaterEmailV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkReportScheduleLaterVO** | [**NetworkReportScheduleLaterVO**](NetworkReportScheduleLaterVO.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportLaterEmailV2ByVersionHeader

> OperationResponse ExportLaterEmailV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).NetworkReportScheduleLaterVO(networkReportScheduleLaterVO).Execute()

Export report once later V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	networkReportScheduleLaterVO := *openapiclient.NewNetworkReportScheduleLaterVO([]string{"EmailList_example"}, false, int32(123), int32(123), int64(123)) // NetworkReportScheduleLaterVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportLaterEmailV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).NetworkReportScheduleLaterVO(networkReportScheduleLaterVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportLaterEmailV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportLaterEmailV2ByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportLaterEmailV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportLaterEmailV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **networkReportScheduleLaterVO** | [**NetworkReportScheduleLaterVO**](NetworkReportScheduleLaterVO.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportNowEmailV2

> OperationResponse ExportNowEmailV2(ctx, omadacId, siteId).ReportExportV2(reportExportV2).Execute()

Export report now for email



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportExportV2 := *openapiclient.NewReportExportV2(int64(123), "ReportName_example", int32(123), int64(123), []string{"TabIdList_example"}) // ReportExportV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportNowEmailV2(context.Background(), omadacId, siteId).ReportExportV2(reportExportV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportNowEmailV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportNowEmailV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportNowEmailV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportNowEmailV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportExportV2** | [**ReportExportV2**](ReportExportV2.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportNowEmailV2ByVersionHeader

> OperationResponse ExportNowEmailV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).ReportExportV2(reportExportV2).Execute()

Export report now for email V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	reportExportV2 := *openapiclient.NewReportExportV2(int64(123), "ReportName_example", int32(123), int64(123), []string{"TabIdList_example"}) // ReportExportV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportNowEmailV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).ReportExportV2(reportExportV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportNowEmailV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportNowEmailV2ByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportNowEmailV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportNowEmailV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **reportExportV2** | [**ReportExportV2**](ReportExportV2.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportNowLocal

> OperationResponse ExportNowLocal(ctx, omadacId, siteId).ReportExportV2(reportExportV2).Execute()

Export report now



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportExportV2 := *openapiclient.NewReportExportV2(int64(123), "ReportName_example", int32(123), int64(123), []string{"TabIdList_example"}) // ReportExportV2 |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportNowLocal(context.Background(), omadacId, siteId).ReportExportV2(reportExportV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportNowLocal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportNowLocal`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportNowLocal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportNowLocalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportExportV2** | [**ReportExportV2**](ReportExportV2.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExportNowLocalByVersionHeader

> OperationResponse ExportNowLocalByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).ReportExportV2(reportExportV2).Execute()

Export report now V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	reportExportV2 := *openapiclient.NewReportExportV2(int64(123), "ReportName_example", int32(123), int64(123), []string{"TabIdList_example"}) // ReportExportV2 |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.ExportNowLocalByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).ReportExportV2(reportExportV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.ExportNowLocalByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportNowLocalByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.ExportNowLocalByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportNowLocalByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **reportExportV2** | [**ReportExportV2**](ReportExportV2.md) |  | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllTabs

> OperationResponseReportTabRespVO GetAllTabs(ctx, omadacId, siteId).Execute()

Get report all tabs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetAllTabs(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetAllTabs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllTabs`: OperationResponseReportTabRespVO
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetAllTabs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllTabsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseReportTabRespVO**](OperationResponseReportTabRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllTabsList

> OperationResponseReportTabRespVO GetAllTabsList(ctx, omadacId, siteId).Execute()

Get report all tabs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetAllTabsList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetAllTabsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllTabsList`: OperationResponseReportTabRespVO
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetAllTabsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllTabsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseReportTabRespVO**](OperationResponseReportTabRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCardsInfo

> OperationResponseCardInfoVO GetCardsInfo(ctx, omadacId, siteId).ReportCardQueryVO(reportCardQueryVO).Execute()

Query cards info



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportCardQueryVO := *openapiclient.NewReportCardQueryVO() // ReportCardQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetCardsInfo(context.Background(), omadacId, siteId).ReportCardQueryVO(reportCardQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetCardsInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCardsInfo`: OperationResponseCardInfoVO
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetCardsInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCardsInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportCardQueryVO** | [**ReportCardQueryVO**](ReportCardQueryVO.md) |  | 

### Return type

[**OperationResponseCardInfoVO**](OperationResponseCardInfoVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReportMailServerStatus

> OperationResponseBoolean GetReportMailServerStatus(ctx, omadacId, siteId).Execute()

Get report email availability



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetReportMailServerStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetReportMailServerStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReportMailServerStatus`: OperationResponseBoolean
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetReportMailServerStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReportMailServerStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseBoolean**](OperationResponseBoolean.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduleTimeInfoV2

> OperationResponse GetScheduleTimeInfoV2(ctx, omadacId, siteId).Execute()

Get schedule time info



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetScheduleTimeInfoV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetScheduleTimeInfoV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduleTimeInfoV2`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetScheduleTimeInfoV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduleTimeInfoV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduleTimeInfoV2ByVersionHeader

> OperationResponseNetworkReportScheduleVO GetScheduleTimeInfoV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get schedule time info V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetScheduleTimeInfoV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetScheduleTimeInfoV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduleTimeInfoV2ByVersionHeader`: OperationResponseNetworkReportScheduleVO
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetScheduleTimeInfoV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduleTimeInfoV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseNetworkReportScheduleVO**](OperationResponseNetworkReportScheduleVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTabById

> OperationResponseReportTab GetTabById(ctx, omadacId, siteId, tabId).Execute()

Get all cards in a tab



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	tabId := "tabId_example" // string | tab ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.GetTabById(context.Background(), omadacId, siteId, tabId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.GetTabById``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTabById`: OperationResponseReportTab
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.GetTabById`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tabId** | **string** | tab ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTabByIdRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseReportTab**](OperationResponseReportTab.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RecordTabNetworkReport

> OperationResponseWithoutResult RecordTabNetworkReport(ctx, omadacId, siteId).ReportTab(reportTab).Execute()

Reorder the tab 



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportTab := []openapiclient.ReportTab{*openapiclient.NewReportTab()} // []ReportTab | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.RecordTabNetworkReport(context.Background(), omadacId, siteId).ReportTab(reportTab).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.RecordTabNetworkReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RecordTabNetworkReport`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.RecordTabNetworkReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRecordTabNetworkReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportTab** | [**[]ReportTab**](ReportTab.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTabNetworkReport

> OperationResponseWithoutResult UpdateTabNetworkReport(ctx, omadacId, siteId).ReportTab(reportTab).Execute()

Update tab



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	reportTab := *openapiclient.NewReportTab() // ReportTab | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReportV2API.UpdateTabNetworkReport(context.Background(), omadacId, siteId).ReportTab(reportTab).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReportV2API.UpdateTabNetworkReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTabNetworkReport`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ReportV2API.UpdateTabNetworkReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTabNetworkReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **reportTab** | [**ReportTab**](ReportTab.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

