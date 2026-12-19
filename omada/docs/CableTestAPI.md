# CableTestAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelCableTest1**](CableTestAPI.md#cancelcabletest1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/device/{deviceMac}/cancel/{type} | Cancel cable test
[**CancelCableTestV2**](CableTestAPI.md#cancelcabletestv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/cancel/{type} | Cancel cable test
[**GetCableTestDevicePortsV2**](CableTestAPI.md#getcabletestdeviceportsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/ports/{type} | Get the port list used for cable test
[**GetCableTestDevices**](CableTestAPI.md#getcabletestdevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices | Get device list used for cable test
[**GetCableTestFullResults1**](CableTestAPI.md#getcabletestfullresults1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/device/{deviceMac}/full-results/{type} | Get the cable test full results
[**GetCableTestFullResultsV2**](CableTestAPI.md#getcabletestfullresultsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/full-results/{type} | Get the cable test full results
[**GetCableTestIncrementResults1**](CableTestAPI.md#getcabletestincrementresults1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/device/{deviceMac}/increment-results/{type} | Get the cable test increment results
[**GetCableTestIncrementResultsV2**](CableTestAPI.md#getcabletestincrementresultsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/increment-results/{type} | Get the cable test increment results
[**GetCableTestLogs1**](CableTestAPI.md#getcabletestlogs1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/device/{deviceMac}/logs/{type} | Get the cable test logs
[**GetCableTestLogsV2**](CableTestAPI.md#getcabletestlogsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/logs/{type} | Get the cable test logs
[**StartCableTest1**](CableTestAPI.md#startcabletest1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/device/{deviceMac}/start/{type} | Start cable test
[**StartCableTestV2**](CableTestAPI.md#startcabletestv2) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/devices/{deviceMac}/start/{type} | Start cable test



## CancelCableTest1

> OperationResponseWithoutResult CancelCableTest1(ctx, omadacId, siteId, deviceMac, type_).Execute()

Cancel cable test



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.CancelCableTest1(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.CancelCableTest1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelCableTest1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.CancelCableTest1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelCableTest1Request struct via the builder pattern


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


## CancelCableTestV2

> OperationResponseWithoutResult CancelCableTestV2(ctx, omadacId, siteId, deviceMac, type_).Execute()

Cancel cable test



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.CancelCableTestV2(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.CancelCableTestV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelCableTestV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.CancelCableTestV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelCableTestV2Request struct via the builder pattern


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


## GetCableTestDevicePortsV2

> OperationResponseListCableTestPortOpenApiVO GetCableTestDevicePortsV2(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the port list used for cable test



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestDevicePortsV2(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestDevicePortsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestDevicePortsV2`: OperationResponseListCableTestPortOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestDevicePortsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestDevicePortsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseListCableTestPortOpenApiVO**](OperationResponseListCableTestPortOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestDevices

> OperationResponseGridVOCableTestDeviceOpenApiVO GetCableTestDevices(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get device list used for cable test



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
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,mac,ip,model. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestDevices(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestDevices`: OperationResponseGridVOCableTestDeviceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field name,mac,ip,model. | 

### Return type

[**OperationResponseGridVOCableTestDeviceOpenApiVO**](OperationResponseGridVOCableTestDeviceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestFullResults1

> OperationResponseCableTestResultWithStatusOpenApiVO GetCableTestFullResults1(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test full results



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestFullResults1(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestFullResults1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestFullResults1`: OperationResponseCableTestResultWithStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestFullResults1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestFullResults1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseCableTestResultWithStatusOpenApiVO**](OperationResponseCableTestResultWithStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestFullResultsV2

> OperationResponseCableTestResultWithStatusOpenApiVO GetCableTestFullResultsV2(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test full results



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestFullResultsV2(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestFullResultsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestFullResultsV2`: OperationResponseCableTestResultWithStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestFullResultsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestFullResultsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseCableTestResultWithStatusOpenApiVO**](OperationResponseCableTestResultWithStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestIncrementResults1

> OperationResponseCableTestResultWithStatusOpenApiVO GetCableTestIncrementResults1(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test increment results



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestIncrementResults1(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestIncrementResults1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestIncrementResults1`: OperationResponseCableTestResultWithStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestIncrementResults1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestIncrementResults1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseCableTestResultWithStatusOpenApiVO**](OperationResponseCableTestResultWithStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestIncrementResultsV2

> OperationResponseCableTestResultWithStatusOpenApiVO GetCableTestIncrementResultsV2(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test increment results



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestIncrementResultsV2(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestIncrementResultsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestIncrementResultsV2`: OperationResponseCableTestResultWithStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestIncrementResultsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestIncrementResultsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseCableTestResultWithStatusOpenApiVO**](OperationResponseCableTestResultWithStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestLogs1

> OperationResponseListOsgCableTestLogOpenApiVO GetCableTestLogs1(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test logs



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestLogs1(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestLogs1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestLogs1`: OperationResponseListOsgCableTestLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestLogs1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestLogs1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseListOsgCableTestLogOpenApiVO**](OperationResponseListOsgCableTestLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestLogsV2

> OperationResponseListOsgCableTestLogOpenApiVO GetCableTestLogsV2(ctx, omadacId, siteId, deviceMac, type_).Execute()

Get the cable test logs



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.GetCableTestLogsV2(context.Background(), omadacId, siteId, deviceMac, type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.GetCableTestLogsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestLogsV2`: OperationResponseListOsgCableTestLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.GetCableTestLogsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCableTestLogsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseListOsgCableTestLogOpenApiVO**](OperationResponseListOsgCableTestLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StartCableTest1

> OperationResponseWithoutResult StartCableTest1(ctx, omadacId, siteId, deviceMac, type_).CableTestTestingPortOpenApiVO(cableTestTestingPortOpenApiVO).Execute()

Start cable test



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.
	cableTestTestingPortOpenApiVO := *openapiclient.NewCableTestTestingPortOpenApiVO() // CableTestTestingPortOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.StartCableTest1(context.Background(), omadacId, siteId, deviceMac, type_).CableTestTestingPortOpenApiVO(cableTestTestingPortOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.StartCableTest1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartCableTest1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.StartCableTest1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartCableTest1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **cableTestTestingPortOpenApiVO** | [**CableTestTestingPortOpenApiVO**](CableTestTestingPortOpenApiVO.md) |  | 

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


## StartCableTestV2

> OperationResponseWithoutResult StartCableTestV2(ctx, omadacId, siteId, deviceMac, type_).CableTestTestingPortOpenApiVO(cableTestTestingPortOpenApiVO).Execute()

Start cable test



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
	deviceMac := "deviceMac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	type_ := "type__example" // string | Device Type. Supported type: switch, gateway.
	cableTestTestingPortOpenApiVO := *openapiclient.NewCableTestTestingPortOpenApiVO() // CableTestTestingPortOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CableTestAPI.StartCableTestV2(context.Background(), omadacId, siteId, deviceMac, type_).CableTestTestingPortOpenApiVO(cableTestTestingPortOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CableTestAPI.StartCableTestV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartCableTestV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `CableTestAPI.StartCableTestV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 
**type_** | **string** | Device Type. Supported type: switch, gateway. | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartCableTestV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **cableTestTestingPortOpenApiVO** | [**CableTestTestingPortOpenApiVO**](CableTestTestingPortOpenApiVO.md) |  | 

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

