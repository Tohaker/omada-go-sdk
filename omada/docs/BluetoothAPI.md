# BluetoothAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BatchDeleteBtIbeaconConfig**](BluetoothAPI.md#batchdeletebtibeaconconfig) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config/batch | Batch delete Bluetooth Advertising
[**BatchDeleteBtIbeaconConfigV2**](BluetoothAPI.md#batchdeletebtibeaconconfigv2) | **Delete** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config/batch | Batch delete Bluetooth Advertising v2
[**BatchDeleteBtIbeaconConfigV2ByVersionHeader**](BluetoothAPI.md#batchdeletebtibeaconconfigv2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config/batch-delete | Batch delete Bluetooth Advertising V2
[**BatchDeleteIotServer**](BluetoothAPI.md#batchdeleteiotserver) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers/batch-delete | Batch Delete IoT Transport Stream
[**BatchDeleteIotServerByPost**](BluetoothAPI.md#batchdeleteiotserverbypost) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers/batch-delete | Batch delete existing IoT servers
[**BatchModifyBtIbeaconConfigV2**](BluetoothAPI.md#batchmodifybtibeaconconfigv2) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config/batch-config | Batch modify Bluetooth Advertising
[**BatchModifyBtIbeaconConfigV2ByVersionHeader**](BluetoothAPI.md#batchmodifybtibeaconconfigv2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config/batch-config | Batch modify Bluetooth Advertising V2
[**BatchModifyIotDeviceTransmitPower**](BluetoothAPI.md#batchmodifyiotdevicetransmitpower) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/radio/transmit-power | Batch modify transmit power of IoT devices
[**CreateBtIbeaconConfigV2**](BluetoothAPI.md#createbtibeaconconfigv2) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config | Create Bluetooth Advertising v2
[**CreateBtIbeaconConfigV2ByVersionHeader**](BluetoothAPI.md#createbtibeaconconfigv2byversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config | Create Bluetooth Advertising V2
[**CreateIotServer**](BluetoothAPI.md#createiotserver) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers | Create IoT Transport Stream
[**DeleteBtIbeaconConfigV2**](BluetoothAPI.md#deletebtibeaconconfigv2) | **Delete** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config/{configId} | Delete Bluetooth Advertising v2
[**DeleteBtIbeaconConfigV2ByVersionHeader**](BluetoothAPI.md#deletebtibeaconconfigv2byversionheader) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config/{configId} | Delete Bluetooth Advertising V2
[**DeleteIotServer**](BluetoothAPI.md#deleteiotserver) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers/{serverId} | Delete IoT Transport Stream
[**GetGridBtIbeaconDevices**](BluetoothAPI.md#getgridbtibeacondevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices | Get Bluetooth Advertising devices
[**GetGridBtIbeaconListV2**](BluetoothAPI.md#getgridbtibeaconlistv2) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config | Get Bluetooth Advertising v2
[**GetGridBtIbeaconListV2ByVersionHeader**](BluetoothAPI.md#getgridbtibeaconlistv2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config | Get Bluetooth Advertising V2
[**GetGridIotServer**](BluetoothAPI.md#getgridiotserver) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers | Get IoT Transport Steam
[**GetIotBlueToothAgingTime**](BluetoothAPI.md#getiotbluetoothagingtime) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/aging-time | Get Aging Time
[**GetIotDeviceTransmitPowerInfoList**](BluetoothAPI.md#getiotdevicetransmitpowerinfolist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/radio/transmit-power | Get IoT devices with transmit power
[**GetIotRadioSetting**](BluetoothAPI.md#getiotradiosetting) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/radio | Get IoT radio setting
[**ModifyBtIbeaconConfigV2**](BluetoothAPI.md#modifybtibeaconconfigv2) | **Put** /openapi/v2/{omadacId}/sites/{siteId}/setting/iot/devices/config/{configId} | Modify Bluetooth Advertising v2
[**ModifyBtIbeaconConfigV2ByVersionHeader**](BluetoothAPI.md#modifybtibeaconconfigv2byversionheader) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/devices/config/{configId} | Modify Bluetooth Advertising V2
[**ModifyIotBlueToothAgingTime**](BluetoothAPI.md#modifyiotbluetoothagingtime) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/aging-time | Modify Aging Time
[**ModifyIotRadioSetting**](BluetoothAPI.md#modifyiotradiosetting) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/radio | Modify IoT radio setting
[**ModifyIotServer**](BluetoothAPI.md#modifyiotserver) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/setting/iot/servers/{serverId} | Modify IoT Transport Steam



## BatchDeleteBtIbeaconConfig

> OperationResponseWithoutResult BatchDeleteBtIbeaconConfig(ctx, omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()

Batch delete Bluetooth Advertising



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
	batchDeleteCommonOpenApiVO := *openapiclient.NewBatchDeleteCommonOpenApiVO([]string{"Ids_example"}) // BatchDeleteCommonOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchDeleteBtIbeaconConfig(context.Background(), omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchDeleteBtIbeaconConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteBtIbeaconConfig`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchDeleteBtIbeaconConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteBtIbeaconConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteCommonOpenApiVO** | [**BatchDeleteCommonOpenApiVO**](BatchDeleteCommonOpenApiVO.md) |  | 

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


## BatchDeleteBtIbeaconConfigV2

> OperationResponseWithoutResult BatchDeleteBtIbeaconConfigV2(ctx, omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()

Batch delete Bluetooth Advertising v2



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
	batchDeleteCommonOpenApiVO := *openapiclient.NewBatchDeleteCommonOpenApiVO([]string{"Ids_example"}) // BatchDeleteCommonOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchDeleteBtIbeaconConfigV2(context.Background(), omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchDeleteBtIbeaconConfigV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteBtIbeaconConfigV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchDeleteBtIbeaconConfigV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteBtIbeaconConfigV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteCommonOpenApiVO** | [**BatchDeleteCommonOpenApiVO**](BatchDeleteCommonOpenApiVO.md) |  | 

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


## BatchDeleteBtIbeaconConfigV2ByVersionHeader

> OperationResponseWithoutResult BatchDeleteBtIbeaconConfigV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()

Batch delete Bluetooth Advertising V2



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
	batchDeleteCommonOpenApiVO := *openapiclient.NewBatchDeleteCommonOpenApiVO([]string{"Ids_example"}) // BatchDeleteCommonOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchDeleteBtIbeaconConfigV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchDeleteBtIbeaconConfigV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteBtIbeaconConfigV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchDeleteBtIbeaconConfigV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteBtIbeaconConfigV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **batchDeleteCommonOpenApiVO** | [**BatchDeleteCommonOpenApiVO**](BatchDeleteCommonOpenApiVO.md) |  | 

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


## BatchDeleteIotServer

> OperationResponseWithoutResult BatchDeleteIotServer(ctx, omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()

Batch Delete IoT Transport Stream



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
	batchDeleteCommonOpenApiVO := *openapiclient.NewBatchDeleteCommonOpenApiVO([]string{"Ids_example"}) // BatchDeleteCommonOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchDeleteIotServer(context.Background(), omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchDeleteIotServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteIotServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchDeleteIotServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteIotServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteCommonOpenApiVO** | [**BatchDeleteCommonOpenApiVO**](BatchDeleteCommonOpenApiVO.md) |  | 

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


## BatchDeleteIotServerByPost

> OperationResponseWithoutResult BatchDeleteIotServerByPost(ctx, omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()

Batch delete existing IoT servers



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
	batchDeleteCommonOpenApiVO := *openapiclient.NewBatchDeleteCommonOpenApiVO([]string{"Ids_example"}) // BatchDeleteCommonOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchDeleteIotServerByPost(context.Background(), omadacId, siteId).BatchDeleteCommonOpenApiVO(batchDeleteCommonOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchDeleteIotServerByPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteIotServerByPost`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchDeleteIotServerByPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteIotServerByPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchDeleteCommonOpenApiVO** | [**BatchDeleteCommonOpenApiVO**](BatchDeleteCommonOpenApiVO.md) |  | 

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


## BatchModifyBtIbeaconConfigV2

> OperationResponseWithoutResult BatchModifyBtIbeaconConfigV2(ctx, omadacId, siteId).BatchModifyIbeaconV2OpenApiVO(batchModifyIbeaconV2OpenApiVO).Execute()

Batch modify Bluetooth Advertising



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
	batchModifyIbeaconV2OpenApiVO := *openapiclient.NewBatchModifyIbeaconV2OpenApiVO() // BatchModifyIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchModifyBtIbeaconConfigV2(context.Background(), omadacId, siteId).BatchModifyIbeaconV2OpenApiVO(batchModifyIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchModifyBtIbeaconConfigV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyBtIbeaconConfigV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchModifyBtIbeaconConfigV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifyBtIbeaconConfigV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchModifyIbeaconV2OpenApiVO** | [**BatchModifyIbeaconV2OpenApiVO**](BatchModifyIbeaconV2OpenApiVO.md) |  | 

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


## BatchModifyBtIbeaconConfigV2ByVersionHeader

> OperationResponseWithoutResult BatchModifyBtIbeaconConfigV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).BatchModifyIbeaconV2OpenApiVO(batchModifyIbeaconV2OpenApiVO).Execute()

Batch modify Bluetooth Advertising V2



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
	batchModifyIbeaconV2OpenApiVO := *openapiclient.NewBatchModifyIbeaconV2OpenApiVO() // BatchModifyIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchModifyBtIbeaconConfigV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).BatchModifyIbeaconV2OpenApiVO(batchModifyIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchModifyBtIbeaconConfigV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyBtIbeaconConfigV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchModifyBtIbeaconConfigV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifyBtIbeaconConfigV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **batchModifyIbeaconV2OpenApiVO** | [**BatchModifyIbeaconV2OpenApiVO**](BatchModifyIbeaconV2OpenApiVO.md) |  | 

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


## BatchModifyIotDeviceTransmitPower

> OperationResponseWithoutResult BatchModifyIotDeviceTransmitPower(ctx, omadacId, siteId).BatchConfigIotTransmitPowerOpenApiVO(batchConfigIotTransmitPowerOpenApiVO).Execute()

Batch modify transmit power of IoT devices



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
	batchConfigIotTransmitPowerOpenApiVO := *openapiclient.NewBatchConfigIotTransmitPowerOpenApiVO([]string{"Macs_example"}, false, false) // BatchConfigIotTransmitPowerOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.BatchModifyIotDeviceTransmitPower(context.Background(), omadacId, siteId).BatchConfigIotTransmitPowerOpenApiVO(batchConfigIotTransmitPowerOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.BatchModifyIotDeviceTransmitPower``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyIotDeviceTransmitPower`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.BatchModifyIotDeviceTransmitPower`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifyIotDeviceTransmitPowerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **batchConfigIotTransmitPowerOpenApiVO** | [**BatchConfigIotTransmitPowerOpenApiVO**](BatchConfigIotTransmitPowerOpenApiVO.md) |  | 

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


## CreateBtIbeaconConfigV2

> OperationResponseWithoutResult CreateBtIbeaconConfigV2(ctx, omadacId, siteId).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()

Create Bluetooth Advertising v2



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
	configIotBtIbeaconV2OpenApiVO := *openapiclient.NewConfigIotBtIbeaconV2OpenApiVO("Major_example", "Minor_example", "Name_example", "Uuid_example") // ConfigIotBtIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.CreateBtIbeaconConfigV2(context.Background(), omadacId, siteId).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.CreateBtIbeaconConfigV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBtIbeaconConfigV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.CreateBtIbeaconConfigV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateBtIbeaconConfigV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **configIotBtIbeaconV2OpenApiVO** | [**ConfigIotBtIbeaconV2OpenApiVO**](ConfigIotBtIbeaconV2OpenApiVO.md) |  | 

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


## CreateBtIbeaconConfigV2ByVersionHeader

> OperationResponseWithoutResult CreateBtIbeaconConfigV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()

Create Bluetooth Advertising V2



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
	configIotBtIbeaconV2OpenApiVO := *openapiclient.NewConfigIotBtIbeaconV2OpenApiVO("Major_example", "Minor_example", "Name_example", "Uuid_example") // ConfigIotBtIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.CreateBtIbeaconConfigV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.CreateBtIbeaconConfigV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBtIbeaconConfigV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.CreateBtIbeaconConfigV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateBtIbeaconConfigV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **configIotBtIbeaconV2OpenApiVO** | [**ConfigIotBtIbeaconV2OpenApiVO**](ConfigIotBtIbeaconV2OpenApiVO.md) |  | 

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


## CreateIotServer

> OperationResponseWithoutResult CreateIotServer(ctx, omadacId, siteId).ConfigIotServerOpenApiVO(configIotServerOpenApiVO).Execute()

Create IoT Transport Stream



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
	configIotServerOpenApiVO := *openapiclient.NewConfigIotServerOpenApiVO("AccessToken_example", int32(123), false, "ClientId_example", []int32{int32(123)}, false, "Name_example", false, int32(123), int32(123), "ServerUrl_example") // ConfigIotServerOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.CreateIotServer(context.Background(), omadacId, siteId).ConfigIotServerOpenApiVO(configIotServerOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.CreateIotServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateIotServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.CreateIotServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateIotServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **configIotServerOpenApiVO** | [**ConfigIotServerOpenApiVO**](ConfigIotServerOpenApiVO.md) |  | 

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


## DeleteBtIbeaconConfigV2

> OperationResponseWithoutResult DeleteBtIbeaconConfigV2(ctx, omadacId, siteId, configId).Execute()

Delete Bluetooth Advertising v2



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
	configId := "configId_example" // string | Bluetooth Advertising entry ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.DeleteBtIbeaconConfigV2(context.Background(), omadacId, siteId, configId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.DeleteBtIbeaconConfigV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteBtIbeaconConfigV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.DeleteBtIbeaconConfigV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**configId** | **string** | Bluetooth Advertising entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBtIbeaconConfigV2Request struct via the builder pattern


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


## DeleteBtIbeaconConfigV2ByVersionHeader

> OperationResponseWithoutResult DeleteBtIbeaconConfigV2ByVersionHeader(ctx, omadacId, siteId, configId).ApiVersion(apiVersion).Execute()

Delete Bluetooth Advertising V2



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
	configId := "configId_example" // string | Bluetooth Advertising entry ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.DeleteBtIbeaconConfigV2ByVersionHeader(context.Background(), omadacId, siteId, configId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.DeleteBtIbeaconConfigV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteBtIbeaconConfigV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.DeleteBtIbeaconConfigV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**configId** | **string** | Bluetooth Advertising entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBtIbeaconConfigV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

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


## DeleteIotServer

> OperationResponseWithoutResult DeleteIotServer(ctx, omadacId, siteId, serverId).Execute()

Delete IoT Transport Stream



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
	serverId := "serverId_example" // string | IoT Transport Stream entry ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.DeleteIotServer(context.Background(), omadacId, siteId, serverId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.DeleteIotServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteIotServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.DeleteIotServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**serverId** | **string** | IoT Transport Stream entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIotServerRequest struct via the builder pattern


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


## GetGridBtIbeaconDevices

> OperationResponseGridVOApBtDetailOpenApiVO GetGridBtIbeaconDevices(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get Bluetooth Advertising devices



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
	resp, r, err := apiClient.BluetoothAPI.GetGridBtIbeaconDevices(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetGridBtIbeaconDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridBtIbeaconDevices`: OperationResponseGridVOApBtDetailOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetGridBtIbeaconDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridBtIbeaconDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApBtDetailOpenApiVO**](OperationResponseGridVOApBtDetailOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridBtIbeaconListV2

> GridVOIotBtIbeaconOpenApiVO GetGridBtIbeaconListV2(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get Bluetooth Advertising v2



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
	resp, r, err := apiClient.BluetoothAPI.GetGridBtIbeaconListV2(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetGridBtIbeaconListV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridBtIbeaconListV2`: GridVOIotBtIbeaconOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetGridBtIbeaconListV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridBtIbeaconListV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**GridVOIotBtIbeaconOpenApiVO**](GridVOIotBtIbeaconOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridBtIbeaconListV2ByVersionHeader

> OperationResponseGridVOIotBtIbeaconOpenApiVO GetGridBtIbeaconListV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()

Get Bluetooth Advertising V2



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.GetGridBtIbeaconListV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetGridBtIbeaconListV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridBtIbeaconListV2ByVersionHeader`: OperationResponseGridVOIotBtIbeaconOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetGridBtIbeaconListV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridBtIbeaconListV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOIotBtIbeaconOpenApiVO**](OperationResponseGridVOIotBtIbeaconOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridIotServer

> OperationResponseGridVOIotServerOpenApiVO GetGridIotServer(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get IoT Transport Steam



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
	resp, r, err := apiClient.BluetoothAPI.GetGridIotServer(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetGridIotServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridIotServer`: OperationResponseGridVOIotServerOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetGridIotServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridIotServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOIotServerOpenApiVO**](OperationResponseGridVOIotServerOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIotBlueToothAgingTime

> IotAgingTimeOpenApiVO GetIotBlueToothAgingTime(ctx, omadacId, siteId).Execute()

Get Aging Time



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
	resp, r, err := apiClient.BluetoothAPI.GetIotBlueToothAgingTime(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetIotBlueToothAgingTime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIotBlueToothAgingTime`: IotAgingTimeOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetIotBlueToothAgingTime`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIotBlueToothAgingTimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**IotAgingTimeOpenApiVO**](IotAgingTimeOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIotDeviceTransmitPowerInfoList

> OperationResponseGridVOIotDeviceRadioInfoOpenApiVO GetIotDeviceTransmitPowerInfoList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get IoT devices with transmit power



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field Device Name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.GetIotDeviceTransmitPowerInfoList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetIotDeviceTransmitPowerInfoList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIotDeviceTransmitPowerInfoList`: OperationResponseGridVOIotDeviceRadioInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetIotDeviceTransmitPowerInfoList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIotDeviceTransmitPowerInfoListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field Device Name | 

### Return type

[**OperationResponseGridVOIotDeviceRadioInfoOpenApiVO**](OperationResponseGridVOIotDeviceRadioInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIotRadioSetting

> OperationResponseIotRadioSettingOpenApiVO GetIotRadioSetting(ctx, omadacId, siteId).Execute()

Get IoT radio setting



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
	resp, r, err := apiClient.BluetoothAPI.GetIotRadioSetting(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.GetIotRadioSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIotRadioSetting`: OperationResponseIotRadioSettingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.GetIotRadioSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIotRadioSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseIotRadioSettingOpenApiVO**](OperationResponseIotRadioSettingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyBtIbeaconConfigV2

> OperationResponseWithoutResult ModifyBtIbeaconConfigV2(ctx, omadacId, siteId, configId).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()

Modify Bluetooth Advertising v2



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
	configId := "configId_example" // string | Bluetooth Advertising entry ID
	configIotBtIbeaconV2OpenApiVO := *openapiclient.NewConfigIotBtIbeaconV2OpenApiVO("Major_example", "Minor_example", "Name_example", "Uuid_example") // ConfigIotBtIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.ModifyBtIbeaconConfigV2(context.Background(), omadacId, siteId, configId).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.ModifyBtIbeaconConfigV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyBtIbeaconConfigV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.ModifyBtIbeaconConfigV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**configId** | **string** | Bluetooth Advertising entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyBtIbeaconConfigV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **configIotBtIbeaconV2OpenApiVO** | [**ConfigIotBtIbeaconV2OpenApiVO**](ConfigIotBtIbeaconV2OpenApiVO.md) |  | 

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


## ModifyBtIbeaconConfigV2ByVersionHeader

> OperationResponseWithoutResult ModifyBtIbeaconConfigV2ByVersionHeader(ctx, omadacId, siteId, configId).ApiVersion(apiVersion).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()

Modify Bluetooth Advertising V2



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
	configId := "configId_example" // string | Bluetooth Advertising entry ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	configIotBtIbeaconV2OpenApiVO := *openapiclient.NewConfigIotBtIbeaconV2OpenApiVO("Major_example", "Minor_example", "Name_example", "Uuid_example") // ConfigIotBtIbeaconV2OpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.ModifyBtIbeaconConfigV2ByVersionHeader(context.Background(), omadacId, siteId, configId).ApiVersion(apiVersion).ConfigIotBtIbeaconV2OpenApiVO(configIotBtIbeaconV2OpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.ModifyBtIbeaconConfigV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyBtIbeaconConfigV2ByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.ModifyBtIbeaconConfigV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**configId** | **string** | Bluetooth Advertising entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyBtIbeaconConfigV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **configIotBtIbeaconV2OpenApiVO** | [**ConfigIotBtIbeaconV2OpenApiVO**](ConfigIotBtIbeaconV2OpenApiVO.md) |  | 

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


## ModifyIotBlueToothAgingTime

> OperationResponseWithoutResult ModifyIotBlueToothAgingTime(ctx, omadacId, siteId).IotAgingTimeOpenApiVO(iotAgingTimeOpenApiVO).Execute()

Modify Aging Time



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
	iotAgingTimeOpenApiVO := *openapiclient.NewIotAgingTimeOpenApiVO(int32(123), int32(123)) // IotAgingTimeOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.ModifyIotBlueToothAgingTime(context.Background(), omadacId, siteId).IotAgingTimeOpenApiVO(iotAgingTimeOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.ModifyIotBlueToothAgingTime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyIotBlueToothAgingTime`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.ModifyIotBlueToothAgingTime`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyIotBlueToothAgingTimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **iotAgingTimeOpenApiVO** | [**IotAgingTimeOpenApiVO**](IotAgingTimeOpenApiVO.md) |  | 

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


## ModifyIotRadioSetting

> OperationResponseWithoutResult ModifyIotRadioSetting(ctx, omadacId, siteId).IotRadioSettingOpenApiVO(iotRadioSettingOpenApiVO).Execute()

Modify IoT radio setting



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
	iotRadioSettingOpenApiVO := *openapiclient.NewIotRadioSettingOpenApiVO(false) // IotRadioSettingOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.ModifyIotRadioSetting(context.Background(), omadacId, siteId).IotRadioSettingOpenApiVO(iotRadioSettingOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.ModifyIotRadioSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyIotRadioSetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.ModifyIotRadioSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyIotRadioSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **iotRadioSettingOpenApiVO** | [**IotRadioSettingOpenApiVO**](IotRadioSettingOpenApiVO.md) |  | 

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


## ModifyIotServer

> OperationResponseWithoutResult ModifyIotServer(ctx, omadacId, siteId, serverId).ConfigIotServerOpenApiVO(configIotServerOpenApiVO).Execute()

Modify IoT Transport Steam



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
	serverId := "serverId_example" // string | IoT Transport Stream entry ID
	configIotServerOpenApiVO := *openapiclient.NewConfigIotServerOpenApiVO("AccessToken_example", int32(123), false, "ClientId_example", []int32{int32(123)}, false, "Name_example", false, int32(123), int32(123), "ServerUrl_example") // ConfigIotServerOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BluetoothAPI.ModifyIotServer(context.Background(), omadacId, siteId, serverId).ConfigIotServerOpenApiVO(configIotServerOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BluetoothAPI.ModifyIotServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyIotServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BluetoothAPI.ModifyIotServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**serverId** | **string** | IoT Transport Stream entry ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyIotServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **configIotServerOpenApiVO** | [**ConfigIotServerOpenApiVO**](ConfigIotServerOpenApiVO.md) |  | 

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

