# RemoteAccessAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddTunnel**](RemoteAccessAPI.md#addtunnel) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel | Create new remote access tunnel
[**CreateTunnels**](RemoteAccessAPI.md#createtunnels) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels | Create new remote access tunnel
[**DeleteTunnel**](RemoteAccessAPI.md#deletetunnel) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/{tunnelId} | Delete remote access tunnel information
[**DeleteTunnels**](RemoteAccessAPI.md#deletetunnels) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/{tunnelId} | Delete remote access tunnel information
[**EditTunnel**](RemoteAccessAPI.md#edittunnel) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/{tunnelId} | Modify remote access tunnel information
[**GetDeviceTunnel**](RemoteAccessAPI.md#getdevicetunnel) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/device-tunnel/{localMac} | Get single device tunnel
[**GetEwebInfo**](RemoteAccessAPI.md#getewebinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/{tunnelId}/eweb-info | Get tunnel eweb info
[**GetSingleDeviceTunnel**](RemoteAccessAPI.md#getsingledevicetunnel) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/deviceTunnel/{localMac} | Get single device tunnel
[**GetTunnel**](RemoteAccessAPI.md#gettunnel) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel | Get remote access tunnel
[**GetTunnelStatus**](RemoteAccessAPI.md#gettunnelstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/{tunnelId}/status | Get remote access tunnel&#39;s status
[**GetTunnelStatusNew**](RemoteAccessAPI.md#gettunnelstatusnew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/{tunnelId}/status | Get remote access tunnel&#39;s status
[**GetTunnels**](RemoteAccessAPI.md#gettunnels) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels | Get remote access tunnel
[**GetTunnelsEwebInfo**](RemoteAccessAPI.md#gettunnelsewebinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/{tunnelId}/ewebInfo | Get tunnel eweb info
[**GetTunnelsStatus**](RemoteAccessAPI.md#gettunnelsstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/status | Get all remote access tunnel&#39;s status
[**GetTunnelsStatusNew**](RemoteAccessAPI.md#gettunnelsstatusnew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/status | Get all remote access tunnel&#39;s status
[**ModifyTunnel**](RemoteAccessAPI.md#modifytunnel) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/remoteAccess/tunnel/{tunnelId}/status | Enable/Disable remote access tunnel
[**ModifyTunnelStatusNew**](RemoteAccessAPI.md#modifytunnelstatusnew) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/{tunnelId}/status | Enable/Disable remote access tunnel
[**ModifyTunnels**](RemoteAccessAPI.md#modifytunnels) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/remote-access/tunnels/{tunnelId} | Modify remote access tunnel information



## AddTunnel

> OperationResponseWithoutResult AddTunnel(ctx, omadacId, siteId).NatTraversalTunnelOpenApiVO(natTraversalTunnelOpenApiVO).Execute()

Create new remote access tunnel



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
	natTraversalTunnelOpenApiVO := *openapiclient.NewNatTraversalTunnelOpenApiVO("AppType_example", "LocalAddress_example", int32(123), "Name_example") // NatTraversalTunnelOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.AddTunnel(context.Background(), omadacId, siteId).NatTraversalTunnelOpenApiVO(natTraversalTunnelOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.AddTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddTunnel`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.AddTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **natTraversalTunnelOpenApiVO** | [**NatTraversalTunnelOpenApiVO**](NatTraversalTunnelOpenApiVO.md) |  | 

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


## CreateTunnels

> OperationResponseWithoutResult CreateTunnels(ctx, omadacId, siteId).NatTraversalTunnelOpenApiVO(natTraversalTunnelOpenApiVO).Execute()

Create new remote access tunnel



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
	natTraversalTunnelOpenApiVO := *openapiclient.NewNatTraversalTunnelOpenApiVO("AppType_example", "LocalAddress_example", int32(123), "Name_example") // NatTraversalTunnelOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.CreateTunnels(context.Background(), omadacId, siteId).NatTraversalTunnelOpenApiVO(natTraversalTunnelOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.CreateTunnels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTunnels`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.CreateTunnels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateTunnelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **natTraversalTunnelOpenApiVO** | [**NatTraversalTunnelOpenApiVO**](NatTraversalTunnelOpenApiVO.md) |  | 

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


## DeleteTunnel

> OperationResponseWithoutResult DeleteTunnel(ctx, omadacId, siteId, tunnelId).Execute()

Delete remote access tunnel information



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.DeleteTunnel(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.DeleteTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTunnel`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.DeleteTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTunnelRequest struct via the builder pattern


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


## DeleteTunnels

> OperationResponseWithoutResult DeleteTunnels(ctx, omadacId, siteId, tunnelId).Execute()

Delete remote access tunnel information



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.DeleteTunnels(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.DeleteTunnels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTunnels`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.DeleteTunnels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTunnelsRequest struct via the builder pattern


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


## EditTunnel

> OperationResponseWithoutResult EditTunnel(ctx, omadacId, siteId, tunnelId).NatTraversalTunnelModifyOpenApiVO(natTraversalTunnelModifyOpenApiVO).Execute()

Modify remote access tunnel information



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID
	natTraversalTunnelModifyOpenApiVO := *openapiclient.NewNatTraversalTunnelModifyOpenApiVO("AppType_example") // NatTraversalTunnelModifyOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.EditTunnel(context.Background(), omadacId, siteId, tunnelId).NatTraversalTunnelModifyOpenApiVO(natTraversalTunnelModifyOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.EditTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditTunnel`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.EditTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **natTraversalTunnelModifyOpenApiVO** | [**NatTraversalTunnelModifyOpenApiVO**](NatTraversalTunnelModifyOpenApiVO.md) |  | 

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


## GetDeviceTunnel

> OperationResponseNatTraversalTunnelVO GetDeviceTunnel(ctx, omadacId, siteId, localMac).Execute()

Get single device tunnel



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
	localMac := "localMac_example" // string | Mac of the local target device

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetDeviceTunnel(context.Background(), omadacId, siteId, localMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetDeviceTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceTunnel`: OperationResponseNatTraversalTunnelVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetDeviceTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**localMac** | **string** | Mac of the local target device | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalTunnelVO**](OperationResponseNatTraversalTunnelVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEwebInfo

> OperationResponseNatTraversalEwebInfoVO GetEwebInfo(ctx, omadacId, siteId, tunnelId).Execute()

Get tunnel eweb info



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetEwebInfo(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetEwebInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEwebInfo`: OperationResponseNatTraversalEwebInfoVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetEwebInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEwebInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalEwebInfoVO**](OperationResponseNatTraversalEwebInfoVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSingleDeviceTunnel

> OperationResponseNatTraversalTunnelVO GetSingleDeviceTunnel(ctx, omadacId, siteId, localMac).Execute()

Get single device tunnel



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
	localMac := "localMac_example" // string | Mac of the local target device

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetSingleDeviceTunnel(context.Background(), omadacId, siteId, localMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetSingleDeviceTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSingleDeviceTunnel`: OperationResponseNatTraversalTunnelVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetSingleDeviceTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**localMac** | **string** | Mac of the local target device | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSingleDeviceTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalTunnelVO**](OperationResponseNatTraversalTunnelVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnel

> OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO GetTunnel(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get remote access tunnel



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
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnel(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnel`: OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO**](OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnelStatus

> OperationResponseNatTraversalSingleTunnelStatusVO GetTunnelStatus(ctx, omadacId, siteId, tunnelId).Execute()

Get remote access tunnel's status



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnelStatus(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnelStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnelStatus`: OperationResponseNatTraversalSingleTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnelStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalSingleTunnelStatusVO**](OperationResponseNatTraversalSingleTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnelStatusNew

> OperationResponseNatTraversalSingleTunnelStatusVO GetTunnelStatusNew(ctx, omadacId, siteId, tunnelId).Execute()

Get remote access tunnel's status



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnelStatusNew(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnelStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnelStatusNew`: OperationResponseNatTraversalSingleTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnelStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalSingleTunnelStatusVO**](OperationResponseNatTraversalSingleTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnels

> OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO GetTunnels(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get remote access tunnel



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
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnels(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnels`: OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO**](OperationResponseNatTraversalTunnelGridVONatTraversalTunnelVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnelsEwebInfo

> OperationResponseNatTraversalEwebInfoVO GetTunnelsEwebInfo(ctx, omadacId, siteId, tunnelId).Execute()

Get tunnel eweb info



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnelsEwebInfo(context.Background(), omadacId, siteId, tunnelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnelsEwebInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnelsEwebInfo`: OperationResponseNatTraversalEwebInfoVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnelsEwebInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelsEwebInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseNatTraversalEwebInfoVO**](OperationResponseNatTraversalEwebInfoVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnelsStatus

> OperationResponseNatTraversalTunnelsStatusVO GetTunnelsStatus(ctx, omadacId, siteId).Execute()

Get all remote access tunnel's status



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
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnelsStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnelsStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnelsStatus`: OperationResponseNatTraversalTunnelsStatusVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnelsStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelsStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseNatTraversalTunnelsStatusVO**](OperationResponseNatTraversalTunnelsStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTunnelsStatusNew

> OperationResponseNatTraversalTunnelsStatusVO GetTunnelsStatusNew(ctx, omadacId, siteId).Execute()

Get all remote access tunnel's status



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
	resp, r, err := apiClient.RemoteAccessAPI.GetTunnelsStatusNew(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.GetTunnelsStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTunnelsStatusNew`: OperationResponseNatTraversalTunnelsStatusVO
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.GetTunnelsStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTunnelsStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseNatTraversalTunnelsStatusVO**](OperationResponseNatTraversalTunnelsStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyTunnel

> OperationResponseWithoutResult ModifyTunnel(ctx, omadacId, siteId, tunnelId).NatTraversalTunnelOpenVO(natTraversalTunnelOpenVO).Execute()

Enable/Disable remote access tunnel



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID
	natTraversalTunnelOpenVO := *openapiclient.NewNatTraversalTunnelOpenVO() // NatTraversalTunnelOpenVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.ModifyTunnel(context.Background(), omadacId, siteId, tunnelId).NatTraversalTunnelOpenVO(natTraversalTunnelOpenVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.ModifyTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyTunnel`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.ModifyTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **natTraversalTunnelOpenVO** | [**NatTraversalTunnelOpenVO**](NatTraversalTunnelOpenVO.md) |  | 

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


## ModifyTunnelStatusNew

> OperationResponseWithoutResult ModifyTunnelStatusNew(ctx, omadacId, siteId, tunnelId).NatTraversalTunnelOpenVO(natTraversalTunnelOpenVO).Execute()

Enable/Disable remote access tunnel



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID
	natTraversalTunnelOpenVO := *openapiclient.NewNatTraversalTunnelOpenVO() // NatTraversalTunnelOpenVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.ModifyTunnelStatusNew(context.Background(), omadacId, siteId, tunnelId).NatTraversalTunnelOpenVO(natTraversalTunnelOpenVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.ModifyTunnelStatusNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyTunnelStatusNew`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.ModifyTunnelStatusNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyTunnelStatusNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **natTraversalTunnelOpenVO** | [**NatTraversalTunnelOpenVO**](NatTraversalTunnelOpenVO.md) |  | 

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


## ModifyTunnels

> OperationResponseWithoutResult ModifyTunnels(ctx, omadacId, siteId, tunnelId).NatTraversalTunnelModifyOpenApiVO(natTraversalTunnelModifyOpenApiVO).Execute()

Modify remote access tunnel information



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
	tunnelId := "tunnelId_example" // string | Remote access tunnel ID
	natTraversalTunnelModifyOpenApiVO := *openapiclient.NewNatTraversalTunnelModifyOpenApiVO("AppType_example") // NatTraversalTunnelModifyOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RemoteAccessAPI.ModifyTunnels(context.Background(), omadacId, siteId, tunnelId).NatTraversalTunnelModifyOpenApiVO(natTraversalTunnelModifyOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RemoteAccessAPI.ModifyTunnels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyTunnels`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `RemoteAccessAPI.ModifyTunnels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tunnelId** | **string** | Remote access tunnel ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyTunnelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **natTraversalTunnelModifyOpenApiVO** | [**NatTraversalTunnelModifyOpenApiVO**](NatTraversalTunnelModifyOpenApiVO.md) |  | 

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

