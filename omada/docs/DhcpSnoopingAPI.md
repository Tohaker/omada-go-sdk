# DhcpSnoopingAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateDhcpSnoops**](DhcpSnoopingAPI.md#createdhcpsnoops) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops | Create new dhcp snoops
[**CreateDhcpSnoopsDhcpSnoop**](DhcpSnoopingAPI.md#createdhcpsnoopsdhcpsnoop) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops | Create new DHCP snoops
[**DeleteDhcpSnoop**](DhcpSnoopingAPI.md#deletedhcpsnoop) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops/{dhcpSnoopId} | Delete an existing dhcp snoop
[**DeleteDhcpSnoops**](DhcpSnoopingAPI.md#deletedhcpsnoops) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops/{dhcpSnoopId} | Delete an existing DHCP snoop
[**GetDhcpSnoopImpbs**](DhcpSnoopingAPI.md#getdhcpsnoopimpbs) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops/impbs | Get the impbs with given omadacid, siteid and mac and stackId.
[**GetDhcpSnoopStatus**](DhcpSnoopingAPI.md#getdhcpsnoopstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops/status | Get dhcp snoop status
[**GetDhcpSnoopStatusNew**](DhcpSnoopingAPI.md#getdhcpsnoopstatusnew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops/status | Get DHCP snoop status
[**GetDhcpSnoops**](DhcpSnoopingAPI.md#getdhcpsnoops) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops | Get DHCP snoop list
[**GetGridDhcpSnoops**](DhcpSnoopingAPI.md#getgriddhcpsnoops) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops | Get dhcp snoop list
[**ModifyDhcpSnoop**](DhcpSnoopingAPI.md#modifydhcpsnoop) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops/{dhcpSnoopId} | Modify a dhcp snoop
[**ModifyDhcpSnoopStatus**](DhcpSnoopingAPI.md#modifydhcpsnoopstatus) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/dhcpSnoops/status | Modify dhcp snoop status
[**ModifyDhcpSnoopStatusNew**](DhcpSnoopingAPI.md#modifydhcpsnoopstatusnew) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops/status | Modify DHCP snoop status
[**ModifyDhcpSnoops**](DhcpSnoopingAPI.md#modifydhcpsnoops) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/dhcp-snoops/{dhcpSnoopId} | Modify a DHCP snoop



## CreateDhcpSnoops

> ResponseIdVO CreateDhcpSnoops(ctx, omadacId, siteId).DhcpSnoopVO(dhcpSnoopVO).Execute()

Create new dhcp snoops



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId
	dhcpSnoopVO := *openapiclient.NewDhcpSnoopVO() // DhcpSnoopVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.CreateDhcpSnoops(context.Background(), omadacId, siteId).DhcpSnoopVO(dhcpSnoopVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.CreateDhcpSnoops``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDhcpSnoops`: ResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.CreateDhcpSnoops`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateDhcpSnoopsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dhcpSnoopVO** | [**DhcpSnoopVO**](DhcpSnoopVO.md) |  | 

### Return type

[**ResponseIdVO**](ResponseIdVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDhcpSnoopsDhcpSnoop

> OperationResponseListResponseIdVO CreateDhcpSnoopsDhcpSnoop(ctx, omadacId, siteId).CreateDhcpSnoopOpenApiVO(createDhcpSnoopOpenApiVO).Execute()

Create new DHCP snoops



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
	createDhcpSnoopOpenApiVO := *openapiclient.NewCreateDhcpSnoopOpenApiVO([]openapiclient.DhcpPortSelectionDevice{*openapiclient.NewDhcpPortSelectionDevice()}) // CreateDhcpSnoopOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.CreateDhcpSnoopsDhcpSnoop(context.Background(), omadacId, siteId).CreateDhcpSnoopOpenApiVO(createDhcpSnoopOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.CreateDhcpSnoopsDhcpSnoop``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDhcpSnoopsDhcpSnoop`: OperationResponseListResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.CreateDhcpSnoopsDhcpSnoop`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateDhcpSnoopsDhcpSnoopRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **createDhcpSnoopOpenApiVO** | [**CreateDhcpSnoopOpenApiVO**](CreateDhcpSnoopOpenApiVO.md) |  | 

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


## DeleteDhcpSnoop

> OperationResponseWithoutResult DeleteDhcpSnoop(ctx, omadacId, siteId, dhcpSnoopId).Execute()

Delete an existing dhcp snoop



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId
	dhcpSnoopId := "dhcpSnoopId_example" // string | dhcpSnoopId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.DeleteDhcpSnoop(context.Background(), omadacId, siteId, dhcpSnoopId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.DeleteDhcpSnoop``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteDhcpSnoop`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.DeleteDhcpSnoop`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 
**dhcpSnoopId** | **string** | dhcpSnoopId | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteDhcpSnoopRequest struct via the builder pattern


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


## DeleteDhcpSnoops

> OperationResponseWithoutResult DeleteDhcpSnoops(ctx, omadacId, siteId, dhcpSnoopId).Execute()

Delete an existing DHCP snoop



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
	dhcpSnoopId := "dhcpSnoopId_example" // string | dhcpSnoopId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.DeleteDhcpSnoops(context.Background(), omadacId, siteId, dhcpSnoopId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.DeleteDhcpSnoops``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteDhcpSnoops`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.DeleteDhcpSnoops`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**dhcpSnoopId** | **string** | dhcpSnoopId | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteDhcpSnoopsRequest struct via the builder pattern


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


## GetDhcpSnoopImpbs

> OperationResponse GetDhcpSnoopImpbs(ctx, omadacId, siteId).DhcpSnoopImbpVO(dhcpSnoopImbpVO).Execute()

Get the impbs with given omadacid, siteid and mac and stackId.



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId
	dhcpSnoopImbpVO := *openapiclient.NewDhcpSnoopImbpVO([]openapiclient.PortVO{*openapiclient.NewPortVO()}) // DhcpSnoopImbpVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.GetDhcpSnoopImpbs(context.Background(), omadacId, siteId).DhcpSnoopImbpVO(dhcpSnoopImbpVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.GetDhcpSnoopImpbs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDhcpSnoopImpbs`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.GetDhcpSnoopImpbs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDhcpSnoopImpbsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dhcpSnoopImbpVO** | [**DhcpSnoopImbpVO**](DhcpSnoopImbpVO.md) |  | 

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


## GetDhcpSnoopStatus

> OperationResponseDhcpSnoopStatusVO GetDhcpSnoopStatus(ctx, omadacId, siteId).Execute()

Get dhcp snoop status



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.GetDhcpSnoopStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.GetDhcpSnoopStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDhcpSnoopStatus`: OperationResponseDhcpSnoopStatusVO
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.GetDhcpSnoopStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDhcpSnoopStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDhcpSnoopStatusVO**](OperationResponseDhcpSnoopStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDhcpSnoopStatusNew

> OperationResponseDhcpSnoopStatusVO GetDhcpSnoopStatusNew(ctx, omadacId, siteId).Execute()

Get DHCP snoop status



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
	resp, r, err := apiClient.DhcpSnoopingAPI.GetDhcpSnoopStatusNew(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.GetDhcpSnoopStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDhcpSnoopStatusNew`: OperationResponseDhcpSnoopStatusVO
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.GetDhcpSnoopStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDhcpSnoopStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDhcpSnoopStatusVO**](OperationResponseDhcpSnoopStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDhcpSnoops

> OperationResponseGridVODhcpSnoopVO GetDhcpSnoops(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get DHCP snoop list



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
	resp, r, err := apiClient.DhcpSnoopingAPI.GetDhcpSnoops(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.GetDhcpSnoops``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDhcpSnoops`: OperationResponseGridVODhcpSnoopVO
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.GetDhcpSnoops`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDhcpSnoopsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVODhcpSnoopVO**](OperationResponseGridVODhcpSnoopVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridDhcpSnoops

> OperationResponse GetGridDhcpSnoops(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get dhcp snoop list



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | 
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.GetGridDhcpSnoops(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.GetGridDhcpSnoops``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridDhcpSnoops`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.GetGridDhcpSnoops`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridDhcpSnoopsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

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


## ModifyDhcpSnoop

> OperationResponseWithoutResult ModifyDhcpSnoop(ctx, omadacId, siteId, dhcpSnoopId).DhcpSnoopVO(dhcpSnoopVO).Execute()

Modify a dhcp snoop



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId
	dhcpSnoopId := "dhcpSnoopId_example" // string | dhcpSnoopId
	dhcpSnoopVO := *openapiclient.NewDhcpSnoopVO() // DhcpSnoopVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.ModifyDhcpSnoop(context.Background(), omadacId, siteId, dhcpSnoopId).DhcpSnoopVO(dhcpSnoopVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.ModifyDhcpSnoop``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDhcpSnoop`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.ModifyDhcpSnoop`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 
**dhcpSnoopId** | **string** | dhcpSnoopId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDhcpSnoopRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **dhcpSnoopVO** | [**DhcpSnoopVO**](DhcpSnoopVO.md) |  | 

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


## ModifyDhcpSnoopStatus

> OperationResponseWithoutResult ModifyDhcpSnoopStatus(ctx, omadacId, siteId).DhcpSnoopStatusVO(dhcpSnoopStatusVO).Execute()

Modify dhcp snoop status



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
	omadacId := "omadacId_example" // string | 
	siteId := "siteId_example" // string | siteId
	dhcpSnoopStatusVO := *openapiclient.NewDhcpSnoopStatusVO() // DhcpSnoopStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.ModifyDhcpSnoopStatus(context.Background(), omadacId, siteId).DhcpSnoopStatusVO(dhcpSnoopStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.ModifyDhcpSnoopStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDhcpSnoopStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.ModifyDhcpSnoopStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** |  | 
**siteId** | **string** | siteId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDhcpSnoopStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dhcpSnoopStatusVO** | [**DhcpSnoopStatusVO**](DhcpSnoopStatusVO.md) |  | 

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


## ModifyDhcpSnoopStatusNew

> OperationResponseWithoutResult ModifyDhcpSnoopStatusNew(ctx, omadacId, siteId).DhcpSnoopStatusVO(dhcpSnoopStatusVO).Execute()

Modify DHCP snoop status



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
	dhcpSnoopStatusVO := *openapiclient.NewDhcpSnoopStatusVO() // DhcpSnoopStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.ModifyDhcpSnoopStatusNew(context.Background(), omadacId, siteId).DhcpSnoopStatusVO(dhcpSnoopStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.ModifyDhcpSnoopStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDhcpSnoopStatusNew`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.ModifyDhcpSnoopStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDhcpSnoopStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dhcpSnoopStatusVO** | [**DhcpSnoopStatusVO**](DhcpSnoopStatusVO.md) |  | 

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


## ModifyDhcpSnoops

> OperationResponseWithoutResult ModifyDhcpSnoops(ctx, omadacId, siteId, dhcpSnoopId).ModifyDhcpSnoopOpenApiVO(modifyDhcpSnoopOpenApiVO).Execute()

Modify a DHCP snoop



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
	dhcpSnoopId := "dhcpSnoopId_example" // string | dhcpSnoopId
	modifyDhcpSnoopOpenApiVO := *openapiclient.NewModifyDhcpSnoopOpenApiVO([]openapiclient.PortVO{*openapiclient.NewPortVO()}) // ModifyDhcpSnoopOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DhcpSnoopingAPI.ModifyDhcpSnoops(context.Background(), omadacId, siteId, dhcpSnoopId).ModifyDhcpSnoopOpenApiVO(modifyDhcpSnoopOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DhcpSnoopingAPI.ModifyDhcpSnoops``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDhcpSnoops`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `DhcpSnoopingAPI.ModifyDhcpSnoops`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**dhcpSnoopId** | **string** | dhcpSnoopId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDhcpSnoopsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **modifyDhcpSnoopOpenApiVO** | [**ModifyDhcpSnoopOpenApiVO**](ModifyDhcpSnoopOpenApiVO.md) |  | 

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

