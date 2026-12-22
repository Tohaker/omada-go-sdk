# LogAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BatchDeleteAlertLogsForGlobal**](LogAPI.md#batchdeletealertlogsforglobal) | **Post** /openapi/v1/{omadacId}/logs/alerts/batch-delete | Batch delete global alert log
[**BatchDeleteAlertLogsForSite**](LogAPI.md#batchdeletealertlogsforsite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/logs/alerts/batch-delete | Batch delete site alert log
[**BatchDeleteEventLogsForGlobal**](LogAPI.md#batchdeleteeventlogsforglobal) | **Post** /openapi/v1/{omadacId}/logs/events/batch-delete | Batch delete global event log
[**BatchDeleteEventLogsForSite**](LogAPI.md#batchdeleteeventlogsforsite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/logs/events/batch-delete | Batch delete site event log
[**DeleteAlertLogsForGlobal**](LogAPI.md#deletealertlogsforglobal) | **Delete** /openapi/v1/{omadacId}/logs/alerts/delete | Delete global alert log
[**DeleteAlertLogsForSite**](LogAPI.md#deletealertlogsforsite) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/logs/alerts/delete | Delete site alert log
[**DeleteEventLogsForGlobal**](LogAPI.md#deleteeventlogsforglobal) | **Delete** /openapi/v1/{omadacId}/logs/events/delete | Delete global event log
[**DeleteEventLogsForSite**](LogAPI.md#deleteeventlogsforsite) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/logs/events/delete | Delete site event log
[**ExportLogListForGlobal**](LogAPI.md#exportloglistforglobal) | **Post** /openapi/v1/{omadacId}/logs/export | Export log list in global view
[**GetAlertLogsForGlobal**](LogAPI.md#getalertlogsforglobal) | **Get** /openapi/v1/{omadacId}/logs/alerts | Get global alert log list
[**GetAlertLogsForSite**](LogAPI.md#getalertlogsforsite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/logs/alerts | Get site alert log list
[**GetEventDeviceCountForGlobal**](LogAPI.md#geteventdevicecountforglobal) | **Get** /openapi/v1/{omadacId}/logs/events/device/count | Get global Device-tab event log count
[**GetEventDeviceCountForSite**](LogAPI.md#geteventdevicecountforsite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/logs/events/device/count | Get site Device-tab event log count
[**GetEventLogsForGlobal**](LogAPI.md#geteventlogsforglobal) | **Get** /openapi/v1/{omadacId}/logs/events | Get global event log list
[**GetEventLogsForSiteV2ByVersionHeader**](LogAPI.md#geteventlogsforsitev2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/logs/events | Get site event log list V2
[**GetEventSystemCountForGlobal**](LogAPI.md#geteventsystemcountforglobal) | **Get** /openapi/v1/{omadacId}/logs/events/system/count | Get global System-tab event log count
[**GetEventSystemCountForSite**](LogAPI.md#geteventsystemcountforsite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/logs/events/system/count | Get site System-tab event log count
[**GetLogSettingForGlobalV2**](LogAPI.md#getlogsettingforglobalv2) | **Get** /openapi/v2/{omadacId}/log-notification | Get global log notification v2
[**GetLogSettingForGlobalV2ByVersionHeader**](LogAPI.md#getlogsettingforglobalv2byversionheader) | **Get** /openapi/v1/{omadacId}/log-notification | Get global log notification V2
[**GetLogSettingForSiteV2**](LogAPI.md#getlogsettingforsitev2) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/site/log-notification | Get site log notification v2
[**GetLogSettingForSiteV2ByVersionHeader**](LogAPI.md#getlogsettingforsitev2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/site/log-notification | Get site log notification V2
[**GetRemoteLoggingSettingTip**](LogAPI.md#getremoteloggingsettingtip) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-logging/tip | Get site remote logging setting tip
[**GetRemoteLoggingTip**](LogAPI.md#getremoteloggingtip) | **Get** /openapi/v1/{omadacId}/global/controller/setting/syslog/tip | Get customer remote logging tip
[**ModifyLogSettingGlobalV2**](LogAPI.md#modifylogsettingglobalv2) | **Patch** /openapi/v2/{omadacId}/log-notification | Modify global log notification v2
[**ModifyLogSettingGlobalV2ByVersionHeader**](LogAPI.md#modifylogsettingglobalv2byversionheader) | **Patch** /openapi/v1/{omadacId}/log-notification | Modify global log notification V2
[**ModifyLogSettingSiteV2**](LogAPI.md#modifylogsettingsitev2) | **Patch** /openapi/v2/{omadacId}/sites/{siteId}/site/log-notification | Modify site log notification v2
[**ModifyLogSettingSiteV2ByVersionHeader**](LogAPI.md#modifylogsettingsitev2byversionheader) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/site/log-notification | Modify site log notification V2
[**ResetLogSettingGlobal**](LogAPI.md#resetlogsettingglobal) | **Post** /openapi/v1/{omadacId}/reset/log-notification | Reset global log notification
[**ResetLogSettingSite**](LogAPI.md#resetlogsettingsite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/site/reset/log-notification | Reset site log notification
[**ResolveAlertForSite**](LogAPI.md#resolvealertforsite) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/logs/alerts/resolve | Resolve site alert log



## BatchDeleteAlertLogsForGlobal

> OperationResponseWithoutResult BatchDeleteAlertLogsForGlobal(ctx, omadacId).DeleteGlobalAlertLogListOpenApiVO(deleteGlobalAlertLogListOpenApiVO).Execute()

Batch delete global alert log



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
	deleteGlobalAlertLogListOpenApiVO := *openapiclient.NewDeleteGlobalAlertLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteGlobalAlertLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.BatchDeleteAlertLogsForGlobal(context.Background(), omadacId).DeleteGlobalAlertLogListOpenApiVO(deleteGlobalAlertLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.BatchDeleteAlertLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteAlertLogsForGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.BatchDeleteAlertLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteAlertLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deleteGlobalAlertLogListOpenApiVO** | [**DeleteGlobalAlertLogListOpenApiVO**](DeleteGlobalAlertLogListOpenApiVO.md) |  | 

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


## BatchDeleteAlertLogsForSite

> OperationResponseWithoutResult BatchDeleteAlertLogsForSite(ctx, omadacId, siteId).DeleteSiteAlertLogListOpenApiVO(deleteSiteAlertLogListOpenApiVO).Execute()

Batch delete site alert log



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
	deleteSiteAlertLogListOpenApiVO := *openapiclient.NewDeleteSiteAlertLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteSiteAlertLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.BatchDeleteAlertLogsForSite(context.Background(), omadacId, siteId).DeleteSiteAlertLogListOpenApiVO(deleteSiteAlertLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.BatchDeleteAlertLogsForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteAlertLogsForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.BatchDeleteAlertLogsForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteAlertLogsForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteSiteAlertLogListOpenApiVO** | [**DeleteSiteAlertLogListOpenApiVO**](DeleteSiteAlertLogListOpenApiVO.md) |  | 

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


## BatchDeleteEventLogsForGlobal

> OperationResponseWithoutResult BatchDeleteEventLogsForGlobal(ctx, omadacId).DeleteGlobalEventLogListOpenApiVO(deleteGlobalEventLogListOpenApiVO).Execute()

Batch delete global event log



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
	deleteGlobalEventLogListOpenApiVO := *openapiclient.NewDeleteGlobalEventLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteGlobalEventLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.BatchDeleteEventLogsForGlobal(context.Background(), omadacId).DeleteGlobalEventLogListOpenApiVO(deleteGlobalEventLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.BatchDeleteEventLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteEventLogsForGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.BatchDeleteEventLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteEventLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deleteGlobalEventLogListOpenApiVO** | [**DeleteGlobalEventLogListOpenApiVO**](DeleteGlobalEventLogListOpenApiVO.md) |  | 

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


## BatchDeleteEventLogsForSite

> OperationResponseWithoutResult BatchDeleteEventLogsForSite(ctx, omadacId, siteId).DeleteSiteEventLogListOpenApiVO(deleteSiteEventLogListOpenApiVO).Execute()

Batch delete site event log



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
	deleteSiteEventLogListOpenApiVO := *openapiclient.NewDeleteSiteEventLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteSiteEventLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.BatchDeleteEventLogsForSite(context.Background(), omadacId, siteId).DeleteSiteEventLogListOpenApiVO(deleteSiteEventLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.BatchDeleteEventLogsForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteEventLogsForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.BatchDeleteEventLogsForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteEventLogsForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteSiteEventLogListOpenApiVO** | [**DeleteSiteEventLogListOpenApiVO**](DeleteSiteEventLogListOpenApiVO.md) |  | 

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


## DeleteAlertLogsForGlobal

> OperationResponseWithoutResult DeleteAlertLogsForGlobal(ctx, omadacId).DeleteGlobalAlertLogListOpenApiVO(deleteGlobalAlertLogListOpenApiVO).Execute()

Delete global alert log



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
	deleteGlobalAlertLogListOpenApiVO := *openapiclient.NewDeleteGlobalAlertLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteGlobalAlertLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.DeleteAlertLogsForGlobal(context.Background(), omadacId).DeleteGlobalAlertLogListOpenApiVO(deleteGlobalAlertLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.DeleteAlertLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAlertLogsForGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.DeleteAlertLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAlertLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deleteGlobalAlertLogListOpenApiVO** | [**DeleteGlobalAlertLogListOpenApiVO**](DeleteGlobalAlertLogListOpenApiVO.md) |  | 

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


## DeleteAlertLogsForSite

> OperationResponseWithoutResult DeleteAlertLogsForSite(ctx, omadacId, siteId).DeleteSiteAlertLogListOpenApiVO(deleteSiteAlertLogListOpenApiVO).Execute()

Delete site alert log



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
	deleteSiteAlertLogListOpenApiVO := *openapiclient.NewDeleteSiteAlertLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteSiteAlertLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.DeleteAlertLogsForSite(context.Background(), omadacId, siteId).DeleteSiteAlertLogListOpenApiVO(deleteSiteAlertLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.DeleteAlertLogsForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAlertLogsForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.DeleteAlertLogsForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAlertLogsForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteSiteAlertLogListOpenApiVO** | [**DeleteSiteAlertLogListOpenApiVO**](DeleteSiteAlertLogListOpenApiVO.md) |  | 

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


## DeleteEventLogsForGlobal

> OperationResponseWithoutResult DeleteEventLogsForGlobal(ctx, omadacId).DeleteGlobalEventLogListOpenApiVO(deleteGlobalEventLogListOpenApiVO).Execute()

Delete global event log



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
	deleteGlobalEventLogListOpenApiVO := *openapiclient.NewDeleteGlobalEventLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteGlobalEventLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.DeleteEventLogsForGlobal(context.Background(), omadacId).DeleteGlobalEventLogListOpenApiVO(deleteGlobalEventLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.DeleteEventLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEventLogsForGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.DeleteEventLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEventLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **deleteGlobalEventLogListOpenApiVO** | [**DeleteGlobalEventLogListOpenApiVO**](DeleteGlobalEventLogListOpenApiVO.md) |  | 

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


## DeleteEventLogsForSite

> OperationResponseWithoutResult DeleteEventLogsForSite(ctx, omadacId, siteId).DeleteSiteEventLogListOpenApiVO(deleteSiteEventLogListOpenApiVO).Execute()

Delete site event log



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
	deleteSiteEventLogListOpenApiVO := *openapiclient.NewDeleteSiteEventLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // DeleteSiteEventLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.DeleteEventLogsForSite(context.Background(), omadacId, siteId).DeleteSiteEventLogListOpenApiVO(deleteSiteEventLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.DeleteEventLogsForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEventLogsForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.DeleteEventLogsForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEventLogsForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteSiteEventLogListOpenApiVO** | [**DeleteSiteEventLogListOpenApiVO**](DeleteSiteEventLogListOpenApiVO.md) |  | 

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


## ExportLogListForGlobal

> OperationResponse ExportLogListForGlobal(ctx, omadacId).ExportLogOpenApiVO(exportLogOpenApiVO).Execute()

Export log list in global view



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
	exportLogOpenApiVO := *openapiclient.NewExportLogOpenApiVO(int32(123), []string{"SiteIds_example"}) // ExportLogOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ExportLogListForGlobal(context.Background(), omadacId).ExportLogOpenApiVO(exportLogOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ExportLogListForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportLogListForGlobal`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ExportLogListForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportLogListForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **exportLogOpenApiVO** | [**ExportLogOpenApiVO**](ExportLogOpenApiVO.md) |  | 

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


## GetAlertLogsForGlobal

> OperationResponseAlertLogGridVOAlertLogOpenApiVO GetAlertLogsForGlobal(ctx, omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).FiltersResolved(filtersResolved).Execute()

Get global alert log list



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	filtersModule := "filtersModule_example" // string | Filter query parameters, support field module, it should be a value as follows: System, Device (optional)
	filtersResolved := true // bool | Filter query parameters, support field resolved, it should be a value as follows: true, false (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetAlertLogsForGlobal(context.Background(), omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).FiltersResolved(filtersResolved).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetAlertLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAlertLogsForGlobal`: OperationResponseAlertLogGridVOAlertLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetAlertLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAlertLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersModule** | **string** | Filter query parameters, support field module, it should be a value as follows: System, Device | 
 **filtersResolved** | **bool** | Filter query parameters, support field resolved, it should be a value as follows: true, false | 

### Return type

[**OperationResponseAlertLogGridVOAlertLogOpenApiVO**](OperationResponseAlertLogGridVOAlertLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAlertLogsForSite

> OperationResponseAlertLogGridVOAlertLogOpenApiVO GetAlertLogsForSite(ctx, omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).FiltersResolved(filtersResolved).FiltersKey(filtersKey).Execute()

Get site alert log list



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	filtersModule := "filtersModule_example" // string | Filter query parameters, support field module, it should be a value as follows: System, Device, Client (optional)
	filtersResolved := true // bool | Filter query parameters, support field resolved, it should be a value as follows: true, false (optional)
	filtersKey := "filtersKey_example" // string | Filter query parameters, support field key, example: DEV_DISCONN (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetAlertLogsForSite(context.Background(), omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).FiltersResolved(filtersResolved).FiltersKey(filtersKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetAlertLogsForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAlertLogsForSite`: OperationResponseAlertLogGridVOAlertLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetAlertLogsForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAlertLogsForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersModule** | **string** | Filter query parameters, support field module, it should be a value as follows: System, Device, Client | 
 **filtersResolved** | **bool** | Filter query parameters, support field resolved, it should be a value as follows: true, false | 
 **filtersKey** | **string** | Filter query parameters, support field key, example: DEV_DISCONN | 

### Return type

[**OperationResponseAlertLogGridVOAlertLogOpenApiVO**](OperationResponseAlertLogGridVOAlertLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventDeviceCountForGlobal

> OperationResponseLong GetEventDeviceCountForGlobal(ctx, omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()

Get global Device-tab event log count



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	filtersKey := "filtersKey_example" // string | Filter query parameters, support field key, example: DEV_DISCONN (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventDeviceCountForGlobal(context.Background(), omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventDeviceCountForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventDeviceCountForGlobal`: OperationResponseLong
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventDeviceCountForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventDeviceCountForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **filtersKey** | **string** | Filter query parameters, support field key, example: DEV_DISCONN | 

### Return type

[**OperationResponseLong**](OperationResponseLong.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventDeviceCountForSite

> OperationResponseLong GetEventDeviceCountForSite(ctx, omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()

Get site Device-tab event log count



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	filtersKey := "filtersKey_example" // string | Filter query parameters, support field key, example: DEV_DISCONN (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventDeviceCountForSite(context.Background(), omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventDeviceCountForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventDeviceCountForSite`: OperationResponseLong
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventDeviceCountForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventDeviceCountForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **filtersKey** | **string** | Filter query parameters, support field key, example: DEV_DISCONN | 

### Return type

[**OperationResponseLong**](OperationResponseLong.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventLogsForGlobal

> OperationResponseEventLogGridVOEventLogOpenApiVO GetEventLogsForGlobal(ctx, omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).Execute()

Get global event log list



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	filtersModule := "filtersModule_example" // string | Filter query parameters, support field module, it should be a value as follows: System, Device (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventLogsForGlobal(context.Background(), omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).Page(page).PageSize(pageSize).FiltersModule(filtersModule).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventLogsForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventLogsForGlobal`: OperationResponseEventLogGridVOEventLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventLogsForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventLogsForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersModule** | **string** | Filter query parameters, support field module, it should be a value as follows: System, Device | 

### Return type

[**OperationResponseEventLogGridVOEventLogOpenApiVO**](OperationResponseEventLogGridVOEventLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventLogsForSiteV2ByVersionHeader

> OperationResponseEventLogGridVOEventLogOpenApiVO GetEventLogsForSiteV2ByVersionHeader(ctx, omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersModule(filtersModule).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()

Get site event log list V2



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	filtersModule := "filtersModule_example" // string | Filter query parameters, support field module, it should be a value as follows: System, Device, Client
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventLogsForSiteV2ByVersionHeader(context.Background(), omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersModule(filtersModule).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventLogsForSiteV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventLogsForSiteV2ByVersionHeader`: OperationResponseEventLogGridVOEventLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventLogsForSiteV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventLogsForSiteV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **filtersModule** | **string** | Filter query parameters, support field module, it should be a value as follows: System, Device, Client | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseEventLogGridVOEventLogOpenApiVO**](OperationResponseEventLogGridVOEventLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventSystemCountForGlobal

> OperationResponseLong GetEventSystemCountForGlobal(ctx, omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()

Get global System-tab event log count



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	filtersKey := "filtersKey_example" // string | Filter query parameters, support field key, example: DEV_DISCONN (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventSystemCountForGlobal(context.Background(), omadacId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventSystemCountForGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventSystemCountForGlobal`: OperationResponseLong
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventSystemCountForGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventSystemCountForGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **filtersKey** | **string** | Filter query parameters, support field key, example: DEV_DISCONN | 

### Return type

[**OperationResponseLong**](OperationResponseLong.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEventSystemCountForSite

> OperationResponseLong GetEventSystemCountForSite(ctx, omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()

Get site System-tab event log count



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
	filtersTimeStart := int64(789) // int64 | Filter query parameters, support field time range: start timestamp (ms).
	filtersTimeEnd := int64(789) // int64 | Filter query parameters, support field time range: end timestamp (ms).
	filtersKey := "filtersKey_example" // string | Filter query parameters, support field key, example: DEV_DISCONN (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetEventSystemCountForSite(context.Background(), omadacId, siteId).FiltersTimeStart(filtersTimeStart).FiltersTimeEnd(filtersTimeEnd).FiltersKey(filtersKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetEventSystemCountForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEventSystemCountForSite`: OperationResponseLong
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetEventSystemCountForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEventSystemCountForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersTimeStart** | **int64** | Filter query parameters, support field time range: start timestamp (ms). | 
 **filtersTimeEnd** | **int64** | Filter query parameters, support field time range: end timestamp (ms). | 
 **filtersKey** | **string** | Filter query parameters, support field key, example: DEV_DISCONN | 

### Return type

[**OperationResponseLong**](OperationResponseLong.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogSettingForGlobalV2

> OperationResponseLogNotificationSettingOpenApiV2VO GetLogSettingForGlobalV2(ctx, omadacId).Execute()

Get global log notification v2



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetLogSettingForGlobalV2(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetLogSettingForGlobalV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogSettingForGlobalV2`: OperationResponseLogNotificationSettingOpenApiV2VO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetLogSettingForGlobalV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogSettingForGlobalV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseLogNotificationSettingOpenApiV2VO**](OperationResponseLogNotificationSettingOpenApiV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogSettingForGlobalV2ByVersionHeader

> OperationResponseLogNotificationSettingOpenApiV2VO GetLogSettingForGlobalV2ByVersionHeader(ctx, omadacId).ApiVersion(apiVersion).Execute()

Get global log notification V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetLogSettingForGlobalV2ByVersionHeader(context.Background(), omadacId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetLogSettingForGlobalV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogSettingForGlobalV2ByVersionHeader`: OperationResponseLogNotificationSettingOpenApiV2VO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetLogSettingForGlobalV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogSettingForGlobalV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseLogNotificationSettingOpenApiV2VO**](OperationResponseLogNotificationSettingOpenApiV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogSettingForSiteV2

> OperationResponseLogNotificationSettingOpenApiV2VO GetLogSettingForSiteV2(ctx, omadacId, siteId).Execute()

Get site log notification v2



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
	resp, r, err := apiClient.LogAPI.GetLogSettingForSiteV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetLogSettingForSiteV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogSettingForSiteV2`: OperationResponseLogNotificationSettingOpenApiV2VO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetLogSettingForSiteV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogSettingForSiteV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseLogNotificationSettingOpenApiV2VO**](OperationResponseLogNotificationSettingOpenApiV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogSettingForSiteV2ByVersionHeader

> OperationResponseLogNotificationSettingOpenApiV2VO GetLogSettingForSiteV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get site log notification V2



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
	resp, r, err := apiClient.LogAPI.GetLogSettingForSiteV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetLogSettingForSiteV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogSettingForSiteV2ByVersionHeader`: OperationResponseLogNotificationSettingOpenApiV2VO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetLogSettingForSiteV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogSettingForSiteV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseLogNotificationSettingOpenApiV2VO**](OperationResponseLogNotificationSettingOpenApiV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRemoteLoggingSettingTip

> OperationResponseSiteRemoteLoggingSetting GetRemoteLoggingSettingTip(ctx, omadacId, siteId).Execute()

Get site remote logging setting tip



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
	resp, r, err := apiClient.LogAPI.GetRemoteLoggingSettingTip(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetRemoteLoggingSettingTip``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRemoteLoggingSettingTip`: OperationResponseSiteRemoteLoggingSetting
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetRemoteLoggingSettingTip`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRemoteLoggingSettingTipRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseSiteRemoteLoggingSetting**](OperationResponseSiteRemoteLoggingSetting.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRemoteLoggingTip

> OperationResponseCustomerRemoteLogTipOpenApiVO GetRemoteLoggingTip(ctx, omadacId).Execute()

Get customer remote logging tip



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.GetRemoteLoggingTip(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.GetRemoteLoggingTip``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRemoteLoggingTip`: OperationResponseCustomerRemoteLogTipOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.GetRemoteLoggingTip`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRemoteLoggingTipRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseCustomerRemoteLogTipOpenApiVO**](OperationResponseCustomerRemoteLogTipOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyLogSettingGlobalV2

> OperationResponseWithoutResult ModifyLogSettingGlobalV2(ctx, omadacId).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()

Modify global log notification v2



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
	logNotificationSettingEditOpenApiV2VO := *openapiclient.NewLogNotificationSettingEditOpenApiV2VO(*openapiclient.NewWebhookConfigEditOpenApiVO(false)) // LogNotificationSettingEditOpenApiV2VO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ModifyLogSettingGlobalV2(context.Background(), omadacId).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ModifyLogSettingGlobalV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLogSettingGlobalV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ModifyLogSettingGlobalV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLogSettingGlobalV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **logNotificationSettingEditOpenApiV2VO** | [**LogNotificationSettingEditOpenApiV2VO**](LogNotificationSettingEditOpenApiV2VO.md) |  | 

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


## ModifyLogSettingGlobalV2ByVersionHeader

> OperationResponseWithoutResult ModifyLogSettingGlobalV2ByVersionHeader(ctx, omadacId).ApiVersion(apiVersion).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()

Modify global log notification V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	logNotificationSettingEditOpenApiV2VO := *openapiclient.NewLogNotificationSettingEditOpenApiV2VO(*openapiclient.NewWebhookConfigEditOpenApiVO(false)) // LogNotificationSettingEditOpenApiV2VO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ModifyLogSettingGlobalV2ByVersionHeader(context.Background(), omadacId).ApiVersion(apiVersion).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ModifyLogSettingGlobalV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLogSettingGlobalV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ModifyLogSettingGlobalV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLogSettingGlobalV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **logNotificationSettingEditOpenApiV2VO** | [**LogNotificationSettingEditOpenApiV2VO**](LogNotificationSettingEditOpenApiV2VO.md) |  | 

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


## ModifyLogSettingSiteV2

> OperationResponseWithoutResult ModifyLogSettingSiteV2(ctx, omadacId, siteId).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()

Modify site log notification v2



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
	logNotificationSettingEditOpenApiV2VO := *openapiclient.NewLogNotificationSettingEditOpenApiV2VO(*openapiclient.NewWebhookConfigEditOpenApiVO(false)) // LogNotificationSettingEditOpenApiV2VO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ModifyLogSettingSiteV2(context.Background(), omadacId, siteId).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ModifyLogSettingSiteV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLogSettingSiteV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ModifyLogSettingSiteV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLogSettingSiteV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **logNotificationSettingEditOpenApiV2VO** | [**LogNotificationSettingEditOpenApiV2VO**](LogNotificationSettingEditOpenApiV2VO.md) |  | 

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


## ModifyLogSettingSiteV2ByVersionHeader

> OperationResponseWithoutResult ModifyLogSettingSiteV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()

Modify site log notification V2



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
	logNotificationSettingEditOpenApiV2VO := *openapiclient.NewLogNotificationSettingEditOpenApiV2VO(*openapiclient.NewWebhookConfigEditOpenApiVO(false)) // LogNotificationSettingEditOpenApiV2VO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ModifyLogSettingSiteV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).LogNotificationSettingEditOpenApiV2VO(logNotificationSettingEditOpenApiV2VO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ModifyLogSettingSiteV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLogSettingSiteV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ModifyLogSettingSiteV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLogSettingSiteV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **logNotificationSettingEditOpenApiV2VO** | [**LogNotificationSettingEditOpenApiV2VO**](LogNotificationSettingEditOpenApiV2VO.md) |  | 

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


## ResetLogSettingGlobal

> OperationResponseWithoutResult ResetLogSettingGlobal(ctx, omadacId).Execute()

Reset global log notification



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ResetLogSettingGlobal(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ResetLogSettingGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResetLogSettingGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ResetLogSettingGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiResetLogSettingGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResetLogSettingSite

> OperationResponseWithoutResult ResetLogSettingSite(ctx, omadacId, siteId).Execute()

Reset site log notification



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
	resp, r, err := apiClient.LogAPI.ResetLogSettingSite(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ResetLogSettingSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResetLogSettingSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ResetLogSettingSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiResetLogSettingSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResolveAlertForSite

> OperationResponseWithoutResult ResolveAlertForSite(ctx, omadacId, siteId).ResolveSiteLogListOpenApiVO(resolveSiteLogListOpenApiVO).Execute()

Resolve site alert log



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
	resolveSiteLogListOpenApiVO := *openapiclient.NewResolveSiteLogListOpenApiVO(int64(123), "SelectType_example", int64(123)) // ResolveSiteLogListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogAPI.ResolveAlertForSite(context.Background(), omadacId, siteId).ResolveSiteLogListOpenApiVO(resolveSiteLogListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogAPI.ResolveAlertForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ResolveAlertForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `LogAPI.ResolveAlertForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiResolveAlertForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **resolveSiteLogListOpenApiVO** | [**ResolveSiteLogListOpenApiVO**](ResolveSiteLogListOpenApiVO.md) |  | 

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

