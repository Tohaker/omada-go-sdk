# HealthAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetApHealthDetail**](HealthAPI.md#getaphealthdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/eaps/{apMac}/health/detail | Get AP health detail
[**GetApHealthDetailInBatch**](HealthAPI.md#getaphealthdetailinbatch) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/eaps/health/detail | Batch get ap health detail
[**GetApHealthTimeList**](HealthAPI.md#getaphealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/eaps/{apMac}/health/timeline | Get AP health time line
[**GetClientHealthDetailByVersionHeader**](HealthAPI.md#getclienthealthdetailbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/clients/{clientMac}/health/detail | Get client health detail V2
[**GetClientHealthDetailV2**](HealthAPI.md#getclienthealthdetailv2) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/clients/{clientMac}/health/detail | Get client health detail (V2)
[**GetClientHealthTimeList**](HealthAPI.md#getclienthealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/clients/{clientMac}/health/timeline | Get client health time line
[**GetGatewayHealthDetailInBatch**](HealthAPI.md#getgatewayhealthdetailinbatch) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/gateways/health/detail | Batch get gateway health detail
[**GetMultiOswHealthTimeList**](HealthAPI.md#getmultioswhealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/health/timeline | Batch get switch health time line
[**GetOsgHealthDetail**](HealthAPI.md#getosghealthdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/gateways/{gatewayMac}/health/detail | Get gateway health detail
[**GetOsgHealthTimeList**](HealthAPI.md#getosghealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/gateways/{gatewayMac}/health/timeline | Get gateway health time line
[**GetOswHealthDetail**](HealthAPI.md#getoswhealthdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/health/detail | Get switch health detail
[**GetOswHealthTimeList**](HealthAPI.md#getoswhealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/health/timeline | Get switch health time line
[**GetSiteClientHealthTimeList**](HealthAPI.md#getsiteclienthealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/health/client/timeline | Get site client health time line
[**GetSiteHealthTimeList**](HealthAPI.md#getsitehealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/health/timeline | Get site health time line
[**GetSwitchHealthDetailInBatch**](HealthAPI.md#getswitchhealthdetailinbatch) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/health/detail | Batch get switch health detail
[**GetWifiClientInfoList**](HealthAPI.md#getwificlientinfolist) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/wifi/health/client/list | Query site Wi-Fi top k device/client
[**GetWifiHealthTimeList**](HealthAPI.md#getwifihealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/wifi/health/timeline | Get site Wi-Fi health time line
[**GetWifiSubHealthTimeList**](HealthAPI.md#getwifisubhealthtimelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/wifi/sub/health/timeline | Get site Wi-Fi sub health detail 



## GetApHealthDetail

> OperationResponseApHealthDetailVO GetApHealthDetail(ctx, omadacId, siteId, apMac).Start(start).End(end).Execute()

Get AP health detail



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
	apMac := "apMac_example" // string | AP MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetApHealthDetail(context.Background(), omadacId, siteId, apMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetApHealthDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApHealthDetail`: OperationResponseApHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetApHealthDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**apMac** | **string** | AP MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApHealthDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseApHealthDetailVO**](OperationResponseApHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApHealthDetailInBatch

> OperationResponseGridVODeviceHealthDetailBatchVOApHealthDetailVO GetApHealthDetailInBatch(ctx, omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()

Batch get ap health detail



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
	deviceHealthDetailBatchQueryVO := *openapiclient.NewDeviceHealthDetailBatchQueryVO(int64(123), int64(123)) // DeviceHealthDetailBatchQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetApHealthDetailInBatch(context.Background(), omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetApHealthDetailInBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApHealthDetailInBatch`: OperationResponseGridVODeviceHealthDetailBatchVOApHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetApHealthDetailInBatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApHealthDetailInBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceHealthDetailBatchQueryVO** | [**DeviceHealthDetailBatchQueryVO**](DeviceHealthDetailBatchQueryVO.md) |  | 

### Return type

[**OperationResponseGridVODeviceHealthDetailBatchVOApHealthDetailVO**](OperationResponseGridVODeviceHealthDetailBatchVOApHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApHealthTimeList

> OperationResponseTimeScoreListVO GetApHealthTimeList(ctx, omadacId, siteId, apMac).Start(start).End(end).Execute()

Get AP health time line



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
	apMac := "apMac_example" // string | AP MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetApHealthTimeList(context.Background(), omadacId, siteId, apMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetApHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApHealthTimeList`: OperationResponseTimeScoreListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetApHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**apMac** | **string** | AP MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseTimeScoreListVO**](OperationResponseTimeScoreListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientHealthDetailByVersionHeader

> OperationResponseClientHealthDetailV2VO GetClientHealthDetailByVersionHeader(ctx, omadacId, siteId, clientMac).Start(start).End(end).ApiVersion(apiVersion).Execute()

Get client health detail V2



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
	clientMac := "clientMac_example" // string | Client MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetClientHealthDetailByVersionHeader(context.Background(), omadacId, siteId, clientMac).Start(start).End(end).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetClientHealthDetailByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientHealthDetailByVersionHeader`: OperationResponseClientHealthDetailV2VO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetClientHealthDetailByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**clientMac** | **string** | Client MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientHealthDetailByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseClientHealthDetailV2VO**](OperationResponseClientHealthDetailV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientHealthDetailV2

> OperationResponseClientHealthDetailV2VO GetClientHealthDetailV2(ctx, omadacId, siteId, clientMac).Start(start).End(end).Execute()

Get client health detail (V2)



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
	clientMac := "clientMac_example" // string | Client MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetClientHealthDetailV2(context.Background(), omadacId, siteId, clientMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetClientHealthDetailV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientHealthDetailV2`: OperationResponseClientHealthDetailV2VO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetClientHealthDetailV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**clientMac** | **string** | Client MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientHealthDetailV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseClientHealthDetailV2VO**](OperationResponseClientHealthDetailV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClientHealthTimeList

> OperationResponseTimeScoreListVO GetClientHealthTimeList(ctx, omadacId, siteId, clientMac).Start(start).End(end).Execute()

Get client health time line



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
	clientMac := "clientMac_example" // string | Client MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetClientHealthTimeList(context.Background(), omadacId, siteId, clientMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetClientHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientHealthTimeList`: OperationResponseTimeScoreListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetClientHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**clientMac** | **string** | Client MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseTimeScoreListVO**](OperationResponseTimeScoreListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGatewayHealthDetailInBatch

> OperationResponseGridVODeviceHealthDetailBatchVOOsgHealthDetailVO GetGatewayHealthDetailInBatch(ctx, omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()

Batch get gateway health detail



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
	deviceHealthDetailBatchQueryVO := *openapiclient.NewDeviceHealthDetailBatchQueryVO(int64(123), int64(123)) // DeviceHealthDetailBatchQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetGatewayHealthDetailInBatch(context.Background(), omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetGatewayHealthDetailInBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGatewayHealthDetailInBatch`: OperationResponseGridVODeviceHealthDetailBatchVOOsgHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetGatewayHealthDetailInBatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGatewayHealthDetailInBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceHealthDetailBatchQueryVO** | [**DeviceHealthDetailBatchQueryVO**](DeviceHealthDetailBatchQueryVO.md) |  | 

### Return type

[**OperationResponseGridVODeviceHealthDetailBatchVOOsgHealthDetailVO**](OperationResponseGridVODeviceHealthDetailBatchVOOsgHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMultiOswHealthTimeList

> OperationResponseHealthTimeLineVO GetMultiOswHealthTimeList(ctx, omadacId, siteId).Macs(macs).Start(start).End(end).Execute()

Batch get switch health time line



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
	macs := "macs_example" // string | Switch MAC address list, using comma separator, like AA-BB-CC-DD-EE-FF,FF-EE-DD-CC-BB-AA
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetMultiOswHealthTimeList(context.Background(), omadacId, siteId).Macs(macs).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetMultiOswHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMultiOswHealthTimeList`: OperationResponseHealthTimeLineVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetMultiOswHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMultiOswHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **macs** | **string** | Switch MAC address list, using comma separator, like AA-BB-CC-DD-EE-FF,FF-EE-DD-CC-BB-AA | 
 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseHealthTimeLineVO**](OperationResponseHealthTimeLineVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOsgHealthDetail

> OperationResponseOsgHealthDetailVO GetOsgHealthDetail(ctx, omadacId, siteId, gatewayMac).Start(start).End(end).WirelessRouter(wirelessRouter).Execute()

Get gateway health detail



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
	gatewayMac := "gatewayMac_example" // string | Gateway MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000
	wirelessRouter := true // bool | Whether the device is a wireless router (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetOsgHealthDetail(context.Background(), omadacId, siteId, gatewayMac).Start(start).End(end).WirelessRouter(wirelessRouter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetOsgHealthDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOsgHealthDetail`: OperationResponseOsgHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetOsgHealthDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**gatewayMac** | **string** | Gateway MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOsgHealthDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 
 **wirelessRouter** | **bool** | Whether the device is a wireless router | 

### Return type

[**OperationResponseOsgHealthDetailVO**](OperationResponseOsgHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOsgHealthTimeList

> OperationResponseTimeScoreListVO GetOsgHealthTimeList(ctx, omadacId, siteId, gatewayMac).Start(start).End(end).Execute()

Get gateway health time line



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
	gatewayMac := "gatewayMac_example" // string | Gateway MAC address, like AA-BB-CC-DD-EE-FF
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetOsgHealthTimeList(context.Background(), omadacId, siteId, gatewayMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetOsgHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOsgHealthTimeList`: OperationResponseTimeScoreListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetOsgHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**gatewayMac** | **string** | Gateway MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOsgHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseTimeScoreListVO**](OperationResponseTimeScoreListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswHealthDetail

> OperationResponseOswHealthDetailVO GetOswHealthDetail(ctx, omadacId, siteId, switchMac).Start(start).End(end).Execute()

Get switch health detail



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetOswHealthDetail(context.Background(), omadacId, siteId, switchMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetOswHealthDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswHealthDetail`: OperationResponseOswHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetOswHealthDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswHealthDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseOswHealthDetailVO**](OperationResponseOswHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswHealthTimeList

> OperationResponseTimeScoreListVO GetOswHealthTimeList(ctx, omadacId, siteId, switchMac).Start(start).End(end).Execute()

Get switch health time line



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetOswHealthTimeList(context.Background(), omadacId, siteId, switchMac).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetOswHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswHealthTimeList`: OperationResponseTimeScoreListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetOswHealthTimeList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseTimeScoreListVO**](OperationResponseTimeScoreListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSiteClientHealthTimeList

> OperationResponseClientScoreTimelineListVO GetSiteClientHealthTimeList(ctx, omadacId, siteId).Start(start).End(end).Execute()

Get site client health time line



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetSiteClientHealthTimeList(context.Background(), omadacId, siteId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetSiteClientHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSiteClientHealthTimeList`: OperationResponseClientScoreTimelineListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetSiteClientHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSiteClientHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseClientScoreTimelineListVO**](OperationResponseClientScoreTimelineListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSiteHealthTimeList

> OperationResponseSiteScoreTimelineListVO GetSiteHealthTimeList(ctx, omadacId, siteId).Start(start).End(end).Execute()

Get site health time line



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetSiteHealthTimeList(context.Background(), omadacId, siteId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetSiteHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSiteHealthTimeList`: OperationResponseSiteScoreTimelineListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetSiteHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSiteHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseSiteScoreTimelineListVO**](OperationResponseSiteScoreTimelineListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchHealthDetailInBatch

> OperationResponseGridVODeviceHealthDetailBatchVOOswHealthDetailVO GetSwitchHealthDetailInBatch(ctx, omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()

Batch get switch health detail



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
	deviceHealthDetailBatchQueryVO := *openapiclient.NewDeviceHealthDetailBatchQueryVO(int64(123), int64(123)) // DeviceHealthDetailBatchQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetSwitchHealthDetailInBatch(context.Background(), omadacId, siteId).DeviceHealthDetailBatchQueryVO(deviceHealthDetailBatchQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetSwitchHealthDetailInBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchHealthDetailInBatch`: OperationResponseGridVODeviceHealthDetailBatchVOOswHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetSwitchHealthDetailInBatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSwitchHealthDetailInBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deviceHealthDetailBatchQueryVO** | [**DeviceHealthDetailBatchQueryVO**](DeviceHealthDetailBatchQueryVO.md) |  | 

### Return type

[**OperationResponseGridVODeviceHealthDetailBatchVOOswHealthDetailVO**](OperationResponseGridVODeviceHealthDetailBatchVOOswHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWifiClientInfoList

> OperationResponseWifiClientInfoVO GetWifiClientInfoList(ctx, omadacId, siteId).WifiDeviceAndClientQueryVO(wifiDeviceAndClientQueryVO).Execute()

Query site Wi-Fi top k device/client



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
	wifiDeviceAndClientQueryVO := *openapiclient.NewWifiDeviceAndClientQueryVO(int64(123)) // WifiDeviceAndClientQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetWifiClientInfoList(context.Background(), omadacId, siteId).WifiDeviceAndClientQueryVO(wifiDeviceAndClientQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetWifiClientInfoList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWifiClientInfoList`: OperationResponseWifiClientInfoVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetWifiClientInfoList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWifiClientInfoListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **wifiDeviceAndClientQueryVO** | [**WifiDeviceAndClientQueryVO**](WifiDeviceAndClientQueryVO.md) |  | 

### Return type

[**OperationResponseWifiClientInfoVO**](OperationResponseWifiClientInfoVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWifiHealthTimeList

> OperationResponseTimeScoreListVO GetWifiHealthTimeList(ctx, omadacId, siteId).Start(start).End(end).Execute()

Get site Wi-Fi health time line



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetWifiHealthTimeList(context.Background(), omadacId, siteId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetWifiHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWifiHealthTimeList`: OperationResponseTimeScoreListVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetWifiHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWifiHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseTimeScoreListVO**](OperationResponseTimeScoreListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWifiSubHealthTimeList

> OperationResponseWifiHealthDetailVO GetWifiSubHealthTimeList(ctx, omadacId, siteId).Start(start).End(end).Execute()

Get site Wi-Fi sub health detail 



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
	start := int64(789) // int64 | Start timestamp, in milliseconds, such as 1749513600000
	end := int64(789) // int64 | End timestamp, in milliseconds, such as 1749600000000

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HealthAPI.GetWifiSubHealthTimeList(context.Background(), omadacId, siteId).Start(start).End(end).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HealthAPI.GetWifiSubHealthTimeList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWifiSubHealthTimeList`: OperationResponseWifiHealthDetailVO
	fmt.Fprintf(os.Stdout, "Response from `HealthAPI.GetWifiSubHealthTimeList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWifiSubHealthTimeListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 
 **end** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 

### Return type

[**OperationResponseWifiHealthDetailVO**](OperationResponseWifiHealthDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

