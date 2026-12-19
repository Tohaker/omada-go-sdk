# DataExportAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExportAlertLogForGlobalByVersionHeader**](DataExportAPI.md#exportalertlogforglobalbyversionheader) | **Post** /openapi/v1/{omadacId}/files/alert/logs/export | Export selected global alert logs V2
[**ExportAlertLogForSiteByVersionHeader**](DataExportAPI.md#exportalertlogforsitebyversionheader) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/alert/logs/export | Export selected site alert logs V2
[**ExportEventLogForGlobalByVersionHeader**](DataExportAPI.md#exporteventlogforglobalbyversionheader) | **Post** /openapi/v1/{omadacId}/files/event/logs/export | Export selected global event logs V2
[**ExportEventLogForSiteByVersionHeader**](DataExportAPI.md#exporteventlogforsitebyversionheader) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/event/logs/export | Export selected site event logs V2
[**ExportSiteRogueApZipFile**](DataExportAPI.md#exportsiterogueapzipfile) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/rogue-ap/export/{format} | Export site Rogue AP scan results



## ExportAlertLogForGlobalByVersionHeader

> OperationResponseWithoutResult ExportAlertLogForGlobalByVersionHeader(ctx, omadacId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()

Export selected global alert logs V2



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
	exportEventLogListVO := *openapiclient.NewExportEventLogListVO(int32(123), int32(123)) // ExportEventLogListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataExportAPI.ExportAlertLogForGlobalByVersionHeader(context.Background(), omadacId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataExportAPI.ExportAlertLogForGlobalByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportAlertLogForGlobalByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DataExportAPI.ExportAlertLogForGlobalByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportAlertLogForGlobalByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **exportEventLogListVO** | [**ExportEventLogListVO**](ExportEventLogListVO.md) |  | 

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


## ExportAlertLogForSiteByVersionHeader

> OperationResponseWithoutResult ExportAlertLogForSiteByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()

Export selected site alert logs V2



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
	exportEventLogListVO := *openapiclient.NewExportEventLogListVO(int32(123), int32(123)) // ExportEventLogListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataExportAPI.ExportAlertLogForSiteByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataExportAPI.ExportAlertLogForSiteByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportAlertLogForSiteByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DataExportAPI.ExportAlertLogForSiteByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportAlertLogForSiteByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **exportEventLogListVO** | [**ExportEventLogListVO**](ExportEventLogListVO.md) |  | 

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


## ExportEventLogForGlobalByVersionHeader

> OperationResponseWithoutResult ExportEventLogForGlobalByVersionHeader(ctx, omadacId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()

Export selected global event logs V2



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
	exportEventLogListVO := *openapiclient.NewExportEventLogListVO(int32(123), int32(123)) // ExportEventLogListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataExportAPI.ExportEventLogForGlobalByVersionHeader(context.Background(), omadacId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataExportAPI.ExportEventLogForGlobalByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportEventLogForGlobalByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DataExportAPI.ExportEventLogForGlobalByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportEventLogForGlobalByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **exportEventLogListVO** | [**ExportEventLogListVO**](ExportEventLogListVO.md) |  | 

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


## ExportEventLogForSiteByVersionHeader

> OperationResponseWithoutResult ExportEventLogForSiteByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()

Export selected site event logs V2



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
	exportEventLogListVO := *openapiclient.NewExportEventLogListVO(int32(123), int32(123)) // ExportEventLogListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataExportAPI.ExportEventLogForSiteByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).ExportEventLogListVO(exportEventLogListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataExportAPI.ExportEventLogForSiteByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportEventLogForSiteByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DataExportAPI.ExportEventLogForSiteByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportEventLogForSiteByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **exportEventLogListVO** | [**ExportEventLogListVO**](ExportEventLogListVO.md) |  | 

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


## ExportSiteRogueApZipFile

> OperationResponseWithoutResult ExportSiteRogueApZipFile(ctx, omadacId, siteId, format).Execute()

Export site Rogue AP scan results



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
	format := "format_example" // string | File format. 0: CSV, 1: XLSX

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataExportAPI.ExportSiteRogueApZipFile(context.Background(), omadacId, siteId, format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataExportAPI.ExportSiteRogueApZipFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportSiteRogueApZipFile`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DataExportAPI.ExportSiteRogueApZipFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**format** | **string** | File format. 0: CSV, 1: XLSX | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportSiteRogueApZipFileRequest struct via the builder pattern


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

