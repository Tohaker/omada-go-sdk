# IMPBAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateArpDetects**](IMPBAPI.md#createarpdetects) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects | Create new ARP detects
[**CreateImpbs**](IMPBAPI.md#createimpbs) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/impbs | Create new impbs
[**CreateImport**](IMPBAPI.md#createimport) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/impbs/import | Import the static impbs from file
[**CreatePortLagVlans**](IMPBAPI.md#createportlagvlans) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/portLagVlans | Fetch the ARP detect port or standard port or LAG to VLANs map of one OSW
[**DeleteArpDetects**](IMPBAPI.md#deletearpdetects) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/{arpDetectId} | Delete an existing ARP detect
[**DeleteImpb**](IMPBAPI.md#deleteimpb) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/impbs/{impbId} | Delete an IMPB entry
[**DownloadImpbImportResult**](IMPBAPI.md#downloadimpbimportresult) | **Get** /openapi/v1/{omadacId}/files/sites/{siteId}/impbs/import-result | Download the static impbs import result
[**GetArpDetectStatus**](IMPBAPI.md#getarpdetectstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/status | Get ARP detect status
[**GetArpDetects**](IMPBAPI.md#getarpdetects) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects | Get ARP detect list
[**GetGridImpbs**](IMPBAPI.md#getgridimpbs) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/impbs | Get IMPB list
[**GetImpbSnoopStatus**](IMPBAPI.md#getimpbsnoopstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/impbs/snoop/status | Get IMPB snooping status
[**GetOswImpbPortLagIdVlans**](IMPBAPI.md#getoswimpbportlagidvlans) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/impbs/portLagVlans | Fetch the IMPB port or standard port or LAG to VLANs map of one OSW
[**ImportImpbsFromFile**](IMPBAPI.md#importimpbsfromfile) | **Post** /openapi/v1/{omadacId}/files/sites/{siteId}/impbs/import | Import the static impbs from file
[**ModifyArpDetectStatus**](IMPBAPI.md#modifyarpdetectstatus) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/status | Modify ARP detect status
[**ModifyArpDetects**](IMPBAPI.md#modifyarpdetects) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/arpDetects/{arpDetectId} | Modify a ARP detect
[**ModifyImpb**](IMPBAPI.md#modifyimpb) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/impbs/{impbId} | Modify an IMPB entry
[**ModifyImpbEntryStatus**](IMPBAPI.md#modifyimpbentrystatus) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/impbs/status/{impbId} | Modify the enable status of IMPB entries
[**ModifyImpbSnoopStatus**](IMPBAPI.md#modifyimpbsnoopstatus) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/impbs/snoop/status | Modify IMPB snooping status



## CreateArpDetects

> OperationResponseListResponseIdVO CreateArpDetects(ctx, omadacId, siteId).ArpDetectVO(arpDetectVO).Execute()

Create new ARP detects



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
	arpDetectVO := *openapiclient.NewArpDetectVO() // ArpDetectVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.CreateArpDetects(context.Background(), omadacId, siteId).ArpDetectVO(arpDetectVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.CreateArpDetects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateArpDetects`: OperationResponseListResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.CreateArpDetects`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateArpDetectsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **arpDetectVO** | [**ArpDetectVO**](ArpDetectVO.md) |  | 

### Return type

[**OperationResponseListResponseIdVO**](OperationResponseListResponseIdVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateImpbs

> OperationResponseResponseIdVO CreateImpbs(ctx, omadacId, siteId).ArpDetectVO(arpDetectVO).Execute()

Create new impbs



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
	arpDetectVO := *openapiclient.NewArpDetectVO() // ArpDetectVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.CreateImpbs(context.Background(), omadacId, siteId).ArpDetectVO(arpDetectVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.CreateImpbs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateImpbs`: OperationResponseResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.CreateImpbs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateImpbsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **arpDetectVO** | [**ArpDetectVO**](ArpDetectVO.md) |  | 

### Return type

[**OperationResponseResponseIdVO**](OperationResponseResponseIdVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateImport

> OperationResponseStaticImpbVO CreateImport(ctx, omadacId, siteId).UploadIspFileRequest(uploadIspFileRequest).Execute()

Import the static impbs from file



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
	uploadIspFileRequest := *openapiclient.NewUploadIspFileRequest("TODO") // UploadIspFileRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.CreateImport(context.Background(), omadacId, siteId).UploadIspFileRequest(uploadIspFileRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.CreateImport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateImport`: OperationResponseStaticImpbVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.CreateImport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateImportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **uploadIspFileRequest** | [**UploadIspFileRequest**](UploadIspFileRequest.md) |  | 

### Return type

[**OperationResponseStaticImpbVO**](OperationResponseStaticImpbVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreatePortLagVlans

> OperationResponseOswAndValidVlansMapVO CreatePortLagVlans(ctx, omadacId, siteId).ArpDetectOswVO(arpDetectOswVO).Execute()

Fetch the ARP detect port or standard port or LAG to VLANs map of one OSW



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
	arpDetectOswVO := *openapiclient.NewArpDetectOswVO() // ArpDetectOswVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.CreatePortLagVlans(context.Background(), omadacId, siteId).ArpDetectOswVO(arpDetectOswVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.CreatePortLagVlans``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePortLagVlans`: OperationResponseOswAndValidVlansMapVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.CreatePortLagVlans`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreatePortLagVlansRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **arpDetectOswVO** | [**ArpDetectOswVO**](ArpDetectOswVO.md) |  | 

### Return type

[**OperationResponseOswAndValidVlansMapVO**](OperationResponseOswAndValidVlansMapVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteArpDetects

> OperationResponseWithoutResult DeleteArpDetects(ctx, omadacId, siteId, arpDetectId).Execute()

Delete an existing ARP detect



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
	arpDetectId := "arpDetectId_example" // string | arpDetectId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.DeleteArpDetects(context.Background(), omadacId, siteId, arpDetectId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.DeleteArpDetects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteArpDetects`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.DeleteArpDetects`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**arpDetectId** | **string** | arpDetectId | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteArpDetectsRequest struct via the builder pattern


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


## DeleteImpb

> OperationResponseWithoutResult DeleteImpb(ctx, omadacId, siteId, impbId).Execute()

Delete an IMPB entry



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
	impbId := "impbId_example" // string | impbId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.DeleteImpb(context.Background(), omadacId, siteId, impbId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.DeleteImpb``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteImpb`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.DeleteImpb`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**impbId** | **string** | impbId | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteImpbRequest struct via the builder pattern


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


## DownloadImpbImportResult

> OperationResponse DownloadImpbImportResult(ctx, omadacId, siteId).Execute()

Download the static impbs import result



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
	resp, r, err := apiClient.IMPBAPI.DownloadImpbImportResult(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.DownloadImpbImportResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadImpbImportResult`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.DownloadImpbImportResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadImpbImportResultRequest struct via the builder pattern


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


## GetArpDetectStatus

> OperationResponseArpDetectStatusVO GetArpDetectStatus(ctx, omadacId, siteId).Execute()

Get ARP detect status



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
	resp, r, err := apiClient.IMPBAPI.GetArpDetectStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.GetArpDetectStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetArpDetectStatus`: OperationResponseArpDetectStatusVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.GetArpDetectStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetArpDetectStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseArpDetectStatusVO**](OperationResponseArpDetectStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetArpDetects

> OperationResponseGridVOArpDetectVO GetArpDetects(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get ARP detect list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.GetArpDetects(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.GetArpDetects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetArpDetects`: OperationResponseGridVOArpDetectVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.GetArpDetects`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetArpDetectsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOArpDetectVO**](OperationResponseGridVOArpDetectVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridImpbs

> OperationResponseGridVOArpDetectVO GetGridImpbs(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get IMPB list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.GetGridImpbs(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.GetGridImpbs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridImpbs`: OperationResponseGridVOArpDetectVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.GetGridImpbs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridImpbsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOArpDetectVO**](OperationResponseGridVOArpDetectVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetImpbSnoopStatus

> OperationResponseImpbSnoopStatusVO GetImpbSnoopStatus(ctx, omadacId, siteId).Execute()

Get IMPB snooping status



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
	resp, r, err := apiClient.IMPBAPI.GetImpbSnoopStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.GetImpbSnoopStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetImpbSnoopStatus`: OperationResponseImpbSnoopStatusVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.GetImpbSnoopStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetImpbSnoopStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseImpbSnoopStatusVO**](OperationResponseImpbSnoopStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswImpbPortLagIdVlans

> OperationResponseOswAndValidVlansMapVO GetOswImpbPortLagIdVlans(ctx, omadacId, siteId).ArpDetectOswVO(arpDetectOswVO).Execute()

Fetch the IMPB port or standard port or LAG to VLANs map of one OSW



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
	arpDetectOswVO := *openapiclient.NewArpDetectOswVO() // ArpDetectOswVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.GetOswImpbPortLagIdVlans(context.Background(), omadacId, siteId).ArpDetectOswVO(arpDetectOswVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.GetOswImpbPortLagIdVlans``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswImpbPortLagIdVlans`: OperationResponseOswAndValidVlansMapVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.GetOswImpbPortLagIdVlans`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswImpbPortLagIdVlansRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **arpDetectOswVO** | [**ArpDetectOswVO**](ArpDetectOswVO.md) |  | 

### Return type

[**OperationResponseOswAndValidVlansMapVO**](OperationResponseOswAndValidVlansMapVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ImportImpbsFromFile

> OperationResponseStaticImpbVO ImportImpbsFromFile(ctx, omadacId, siteId).UploadIspFileRequest(uploadIspFileRequest).Execute()

Import the static impbs from file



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
	uploadIspFileRequest := *openapiclient.NewUploadIspFileRequest("TODO") // UploadIspFileRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ImportImpbsFromFile(context.Background(), omadacId, siteId).UploadIspFileRequest(uploadIspFileRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ImportImpbsFromFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImportImpbsFromFile`: OperationResponseStaticImpbVO
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ImportImpbsFromFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiImportImpbsFromFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **uploadIspFileRequest** | [**UploadIspFileRequest**](UploadIspFileRequest.md) |  | 

### Return type

[**OperationResponseStaticImpbVO**](OperationResponseStaticImpbVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyArpDetectStatus

> OperationResponseWithoutResult ModifyArpDetectStatus(ctx, omadacId, siteId).ArpDetectStatusVO(arpDetectStatusVO).Execute()

Modify ARP detect status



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
	arpDetectStatusVO := *openapiclient.NewArpDetectStatusVO() // ArpDetectStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ModifyArpDetectStatus(context.Background(), omadacId, siteId).ArpDetectStatusVO(arpDetectStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ModifyArpDetectStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyArpDetectStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ModifyArpDetectStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyArpDetectStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **arpDetectStatusVO** | [**ArpDetectStatusVO**](ArpDetectStatusVO.md) |  | 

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


## ModifyArpDetects

> OperationResponseWithoutResult ModifyArpDetects(ctx, omadacId, siteId, arpDetectId).ArpDetectVO(arpDetectVO).Execute()

Modify a ARP detect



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
	arpDetectId := "arpDetectId_example" // string | arpDetectId
	arpDetectVO := *openapiclient.NewArpDetectVO() // ArpDetectVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ModifyArpDetects(context.Background(), omadacId, siteId, arpDetectId).ArpDetectVO(arpDetectVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ModifyArpDetects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyArpDetects`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ModifyArpDetects`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**arpDetectId** | **string** | arpDetectId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyArpDetectsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **arpDetectVO** | [**ArpDetectVO**](ArpDetectVO.md) |  | 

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


## ModifyImpb

> OperationResponseWithoutResult ModifyImpb(ctx, omadacId, siteId, impbId).ArpDetectVO(arpDetectVO).Execute()

Modify an IMPB entry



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
	impbId := "impbId_example" // string | impbId
	arpDetectVO := *openapiclient.NewArpDetectVO() // ArpDetectVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ModifyImpb(context.Background(), omadacId, siteId, impbId).ArpDetectVO(arpDetectVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ModifyImpb``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyImpb`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ModifyImpb`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**impbId** | **string** | impbId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyImpbRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **arpDetectVO** | [**ArpDetectVO**](ArpDetectVO.md) |  | 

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


## ModifyImpbEntryStatus

> OperationResponseWithoutResult ModifyImpbEntryStatus(ctx, omadacId, siteId, impbId).ArpDetectEntryStatusVO(arpDetectEntryStatusVO).Execute()

Modify the enable status of IMPB entries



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
	impbId := "impbId_example" // string | impbId
	arpDetectEntryStatusVO := *openapiclient.NewArpDetectEntryStatusVO(false) // ArpDetectEntryStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ModifyImpbEntryStatus(context.Background(), omadacId, siteId, impbId).ArpDetectEntryStatusVO(arpDetectEntryStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ModifyImpbEntryStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyImpbEntryStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ModifyImpbEntryStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**impbId** | **string** | impbId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyImpbEntryStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **arpDetectEntryStatusVO** | [**ArpDetectEntryStatusVO**](ArpDetectEntryStatusVO.md) |  | 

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


## ModifyImpbSnoopStatus

> OperationResponseWithoutResult ModifyImpbSnoopStatus(ctx, omadacId, siteId).ImpbSnoopStatusVO(impbSnoopStatusVO).Execute()

Modify IMPB snooping status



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
	impbSnoopStatusVO := *openapiclient.NewImpbSnoopStatusVO() // ImpbSnoopStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IMPBAPI.ModifyImpbSnoopStatus(context.Background(), omadacId, siteId).ImpbSnoopStatusVO(impbSnoopStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IMPBAPI.ModifyImpbSnoopStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyImpbSnoopStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IMPBAPI.ModifyImpbSnoopStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyImpbSnoopStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **impbSnoopStatusVO** | [**ImpbSnoopStatusVO**](ImpbSnoopStatusVO.md) |  | 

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

