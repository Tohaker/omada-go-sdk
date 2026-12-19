# OSPFAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BatchDeleteOspfInterface**](OSPFAPI.md#batchdeleteospfinterface) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/ospf/interface/batch-delete | Batch delete existing OSPF interfaces
[**BatchDeleteOspfProcess**](OSPFAPI.md#batchdeleteospfprocess) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/ospf/process/batch-delete | Batch delete existing OSPF processes
[**CreateOspfInterface**](OSPFAPI.md#createospfinterface) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/ospf/interface | Create OSPF interface
[**CreateOspfProcess**](OSPFAPI.md#createospfprocess) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/ospf/process | Create OSPF process
[**DeleteOspfInterface**](OSPFAPI.md#deleteospfinterface) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/interface/{ospfInterfaceId} | Delete OSPF interface
[**DeleteOspfProcess**](OSPFAPI.md#deleteospfprocess) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/process/{ospfProcessId} | Delete OSPF process
[**DeleteStackOspfInterface**](OSPFAPI.md#deletestackospfinterface) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ospf-interface/{ospfInterfaceId} | Delete OSPF interface on stack
[**DeleteStackOspfProcess**](OSPFAPI.md#deletestackospfprocess) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ospf-process/{ospfProcessId} | Delete OSPF process on stack
[**GetGridOspfInterface**](OSPFAPI.md#getgridospfinterface) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/ospf/interface | Get OSPF interface list
[**GetGridOspfProcess**](OSPFAPI.md#getgridospfprocess) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/ospf/process | Get OSPF process list
[**GetOspfDevice**](OSPFAPI.md#getospfdevice) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/ospf/device | Get Ospf Device list
[**GetOspfDeviceV2**](OSPFAPI.md#getospfdevicev2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/ospf/devices | Get OSPF device list
[**GetOswVlanIf**](OSPFAPI.md#getoswvlanif) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vlan-interface/switches/{switchMac} | Get switch VLAN interface list for OSPF
[**GetStackVlanIf**](OSPFAPI.md#getstackvlanif) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/vlan-interface/stack/{stackId} | Get stack VLAN interface list for OSPF
[**ModifyOspfInterface**](OSPFAPI.md#modifyospfinterface) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/ospf/interface/{ospfInterfaceId} | Modify OSPF interface
[**ModifyOspfProcess**](OSPFAPI.md#modifyospfprocess) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/ospf/process/{ospfProcessId} | Modify OSPF process



## BatchDeleteOspfInterface

> OperationResponseWithoutResult BatchDeleteOspfInterface(ctx, omadacId, siteId).BatchOspfInterfaceOpenApiVO(batchOspfInterfaceOpenApiVO).Execute()

Batch delete existing OSPF interfaces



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
	batchOspfInterfaceOpenApiVO := *openapiclient.NewBatchOspfInterfaceOpenApiVO([]string{"InterfaceIdList_example"}, int32(123)) // BatchOspfInterfaceOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.BatchDeleteOspfInterface(context.Background(), omadacId, siteId).BatchOspfInterfaceOpenApiVO(batchOspfInterfaceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.BatchDeleteOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteOspfInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.BatchDeleteOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteOspfInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchOspfInterfaceOpenApiVO** | [**BatchOspfInterfaceOpenApiVO**](BatchOspfInterfaceOpenApiVO.md) |  | 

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


## BatchDeleteOspfProcess

> OperationResponseWithoutResult BatchDeleteOspfProcess(ctx, omadacId, siteId).BatchOspfProcessOpenApiVO(batchOspfProcessOpenApiVO).Execute()

Batch delete existing OSPF processes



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
	batchOspfProcessOpenApiVO := *openapiclient.NewBatchOspfProcessOpenApiVO([]string{"ProcessIdList_example"}, int32(123)) // BatchOspfProcessOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.BatchDeleteOspfProcess(context.Background(), omadacId, siteId).BatchOspfProcessOpenApiVO(batchOspfProcessOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.BatchDeleteOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteOspfProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.BatchDeleteOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteOspfProcessRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchOspfProcessOpenApiVO** | [**BatchOspfProcessOpenApiVO**](BatchOspfProcessOpenApiVO.md) |  | 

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


## CreateOspfInterface

> OperationResponseWithoutResult CreateOspfInterface(ctx, omadacId, siteId).OspfInterfaceConfigOpenApiVO(ospfInterfaceConfigOpenApiVO).Execute()

Create OSPF interface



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
	ospfInterfaceConfigOpenApiVO := *openapiclient.NewOspfInterfaceConfigOpenApiVO(int32(123), "DeviceName_example", "Mac_example") // OspfInterfaceConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.CreateOspfInterface(context.Background(), omadacId, siteId).OspfInterfaceConfigOpenApiVO(ospfInterfaceConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.CreateOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOspfInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.CreateOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOspfInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ospfInterfaceConfigOpenApiVO** | [**OspfInterfaceConfigOpenApiVO**](OspfInterfaceConfigOpenApiVO.md) |  | 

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


## CreateOspfProcess

> OperationResponseWithoutResult CreateOspfProcess(ctx, omadacId, siteId).OspfProcessConfigOpenApiVO(ospfProcessConfigOpenApiVO).Execute()

Create OSPF process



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
	ospfProcessConfigOpenApiVO := *openapiclient.NewOspfProcessConfigOpenApiVO(false, "DeviceName_example", "Mac_example", int32(123), int32(123), false) // OspfProcessConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.CreateOspfProcess(context.Background(), omadacId, siteId).OspfProcessConfigOpenApiVO(ospfProcessConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.CreateOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOspfProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.CreateOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOspfProcessRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ospfProcessConfigOpenApiVO** | [**OspfProcessConfigOpenApiVO**](OspfProcessConfigOpenApiVO.md) |  | 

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


## DeleteOspfInterface

> OperationResponseWithoutResult DeleteOspfInterface(ctx, omadacId, siteId, switchMac, ospfInterfaceId).Execute()

Delete OSPF interface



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
	switchMac := "switchMac_example" // string | Switch MAC address, like AA-BB-CC-DD-EE-FF
	ospfInterfaceId := "ospfInterfaceId_example" // string | OSPF Interface ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.DeleteOspfInterface(context.Background(), omadacId, siteId, switchMac, ospfInterfaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.DeleteOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOspfInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.DeleteOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**ospfInterfaceId** | **string** | OSPF Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOspfInterfaceRequest struct via the builder pattern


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


## DeleteOspfProcess

> OperationResponseWithoutResult DeleteOspfProcess(ctx, omadacId, siteId, switchMac, ospfProcessId).Execute()

Delete OSPF process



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
	switchMac := "switchMac_example" // string | Switch MAC address, like AA-BB-CC-DD-EE-FF
	ospfProcessId := "ospfProcessId_example" // string | OSPF Process ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.DeleteOspfProcess(context.Background(), omadacId, siteId, switchMac, ospfProcessId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.DeleteOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOspfProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.DeleteOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**ospfProcessId** | **string** | OSPF Process ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOspfProcessRequest struct via the builder pattern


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


## DeleteStackOspfInterface

> OperationResponseWithoutResult DeleteStackOspfInterface(ctx, omadacId, siteId, stackId, ospfInterfaceId).Execute()

Delete OSPF interface on stack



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
	stackId := "stackId_example" // string | Stack ID
	ospfInterfaceId := "ospfInterfaceId_example" // string | OSPF Interface ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.DeleteStackOspfInterface(context.Background(), omadacId, siteId, stackId, ospfInterfaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.DeleteStackOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackOspfInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.DeleteStackOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**ospfInterfaceId** | **string** | OSPF Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackOspfInterfaceRequest struct via the builder pattern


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


## DeleteStackOspfProcess

> OperationResponseWithoutResult DeleteStackOspfProcess(ctx, omadacId, siteId, stackId, ospfProcessId).Execute()

Delete OSPF process on stack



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
	stackId := "stackId_example" // string | Stack ID
	ospfProcessId := "ospfProcessId_example" // string | OSPF Process ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.DeleteStackOspfProcess(context.Background(), omadacId, siteId, stackId, ospfProcessId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.DeleteStackOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackOspfProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.DeleteStackOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**ospfProcessId** | **string** | OSPF Process ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackOspfProcessRequest struct via the builder pattern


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


## GetGridOspfInterface

> OperationResponseGridVOOspfInterfaceOpenApiVO GetGridOspfInterface(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get OSPF interface list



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
	resp, r, err := apiClient.OSPFAPI.GetGridOspfInterface(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetGridOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridOspfInterface`: OperationResponseGridVOOspfInterfaceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetGridOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridOspfInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOspfInterfaceOpenApiVO**](OperationResponseGridVOOspfInterfaceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridOspfProcess

> OperationResponseGridVOOspfProcessOpenApiVO GetGridOspfProcess(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get OSPF process list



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
	resp, r, err := apiClient.OSPFAPI.GetGridOspfProcess(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetGridOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridOspfProcess`: OperationResponseGridVOOspfProcessOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetGridOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridOspfProcessRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOspfProcessOpenApiVO**](OperationResponseGridVOOspfProcessOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOspfDevice

> OperationResponseListOspfDeviceOpenApiVO GetOspfDevice(ctx, omadacId, siteId).Execute()

Get Ospf Device list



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
	resp, r, err := apiClient.OSPFAPI.GetOspfDevice(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetOspfDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOspfDevice`: OperationResponseListOspfDeviceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetOspfDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOspfDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListOspfDeviceOpenApiVO**](OperationResponseListOspfDeviceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOspfDeviceV2

> OperationResponseListOspfDeviceOpenApiVO GetOspfDeviceV2(ctx, omadacId, siteId).Execute()

Get OSPF device list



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
	resp, r, err := apiClient.OSPFAPI.GetOspfDeviceV2(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetOspfDeviceV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOspfDeviceV2`: OperationResponseListOspfDeviceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetOspfDeviceV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOspfDeviceV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListOspfDeviceOpenApiVO**](OperationResponseListOspfDeviceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswVlanIf

> OperationResponseListVlanInterfaceOpenApiVO GetOswVlanIf(ctx, omadacId, siteId, switchMac).Execute()

Get switch VLAN interface list for OSPF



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
	switchMac := "switchMac_example" // string | Switch MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.GetOswVlanIf(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetOswVlanIf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswVlanIf`: OperationResponseListVlanInterfaceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetOswVlanIf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswVlanIfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListVlanInterfaceOpenApiVO**](OperationResponseListVlanInterfaceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackVlanIf

> OperationResponseListVlanInterfaceOpenApiVO GetStackVlanIf(ctx, omadacId, siteId, stackId).Execute()

Get stack VLAN interface list for OSPF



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
	stackId := "stackId_example" // string | Stack ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.GetStackVlanIf(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.GetStackVlanIf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackVlanIf`: OperationResponseListVlanInterfaceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.GetStackVlanIf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStackVlanIfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListVlanInterfaceOpenApiVO**](OperationResponseListVlanInterfaceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyOspfInterface

> OperationResponseWithoutResult ModifyOspfInterface(ctx, omadacId, siteId, ospfInterfaceId).OspfInterfaceConfigOpenApiVO(ospfInterfaceConfigOpenApiVO).Execute()

Modify OSPF interface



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
	ospfInterfaceId := "ospfInterfaceId_example" // string | OSPF Interface ID
	ospfInterfaceConfigOpenApiVO := *openapiclient.NewOspfInterfaceConfigOpenApiVO(int32(123), "DeviceName_example", "Mac_example") // OspfInterfaceConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.ModifyOspfInterface(context.Background(), omadacId, siteId, ospfInterfaceId).OspfInterfaceConfigOpenApiVO(ospfInterfaceConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.ModifyOspfInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOspfInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.ModifyOspfInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ospfInterfaceId** | **string** | OSPF Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyOspfInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **ospfInterfaceConfigOpenApiVO** | [**OspfInterfaceConfigOpenApiVO**](OspfInterfaceConfigOpenApiVO.md) |  | 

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


## ModifyOspfProcess

> OperationResponseWithoutResult ModifyOspfProcess(ctx, omadacId, siteId, ospfProcessId).OspfProcessConfigOpenApiVO(ospfProcessConfigOpenApiVO).Execute()

Modify OSPF process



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
	ospfProcessId := "ospfProcessId_example" // string | OSPF Process ID
	ospfProcessConfigOpenApiVO := *openapiclient.NewOspfProcessConfigOpenApiVO(false, "DeviceName_example", "Mac_example", int32(123), int32(123), false) // OspfProcessConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OSPFAPI.ModifyOspfProcess(context.Background(), omadacId, siteId, ospfProcessId).OspfProcessConfigOpenApiVO(ospfProcessConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OSPFAPI.ModifyOspfProcess``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOspfProcess`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `OSPFAPI.ModifyOspfProcess`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ospfProcessId** | **string** | OSPF Process ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyOspfProcessRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **ospfProcessConfigOpenApiVO** | [**OspfProcessConfigOpenApiVO**](OspfProcessConfigOpenApiVO.md) |  | 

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

