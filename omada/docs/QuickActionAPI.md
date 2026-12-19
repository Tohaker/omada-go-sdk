# QuickActionAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CheckNetworkWizardParamAndGetPreConfig**](QuickActionAPI.md#checknetworkwizardparamandgetpreconfig) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/check | Check all parameters and generate configuration when creating surveillance network
[**CheckNetworkWizardParamWhenCreate**](QuickActionAPI.md#checknetworkwizardparamwhencreate) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/param-check | Check params when creating surveillance network
[**CheckNetworkWizardPortBindingParam**](QuickActionAPI.md#checknetworkwizardportbindingparam) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/ports-check | Check selected ports when creating surveillance network
[**ConfirmNetworkWizardParam**](QuickActionAPI.md#confirmnetworkwizardparam) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/confirm | Confirm create surveillance network
[**GetAvailableVlan**](QuickActionAPI.md#getavailablevlan) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/available-vlan | Get available VLAN when creating surveillance network
[**GetNetworkWizardAutoEffectDevices**](QuickActionAPI.md#getnetworkwizardautoeffectdevices) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/auto-effect-devices | Query auto effect devices when creating surveillance network
[**GetNetworkWizardDefaultNetwork**](QuickActionAPI.md#getnetworkwizarddefaultnetwork) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/default-network | Get default network of the network wizard
[**GetNetworkWizardDevicePortsInfo**](QuickActionAPI.md#getnetworkwizarddeviceportsinfo) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/devices/ports | Query the port information of the selected devices when creating network
[**GetNetworkWizardStackPortsInfo**](QuickActionAPI.md#getnetworkwizardstackportsinfo) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/stack/ports | Query the port information of the selected stacks when creating network
[**GetNetworkWizardSupportVlanDevices**](QuickActionAPI.md#getnetworkwizardsupportvlandevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/devices | Get device list that can be DHCP server
[**GetSurveillanceDefaultNetworkName**](QuickActionAPI.md#getsurveillancedefaultnetworkname) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/default-network-name | Obtain the default name of the surveillance network(surveillance Network_1,_2...)
[**GetSurveillanceLinkedDevices**](QuickActionAPI.md#getsurveillancelinkeddevices) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/quick-action/network-wizard/surveillance-linked-devices | Obtain the devices that are connected to the surveillance equipment



## CheckNetworkWizardParamAndGetPreConfig

> OperationResponseWizardVlanPreConfigOpenApiVO CheckNetworkWizardParamAndGetPreConfig(ctx, omadacId, siteId).NetworkWizardCreateVlanParamOpenApiVO(networkWizardCreateVlanParamOpenApiVO).Execute()

Check all parameters and generate configuration when creating surveillance network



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
	networkWizardCreateVlanParamOpenApiVO := *openapiclient.NewNetworkWizardCreateVlanParamOpenApiVO(*openapiclient.NewWizardSelectPortBindingBriefVO(), *openapiclient.NewNetworkWizardVlanOpenApiVO(int32(123), "Name_example")) // NetworkWizardCreateVlanParamOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.CheckNetworkWizardParamAndGetPreConfig(context.Background(), omadacId, siteId).NetworkWizardCreateVlanParamOpenApiVO(networkWizardCreateVlanParamOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.CheckNetworkWizardParamAndGetPreConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckNetworkWizardParamAndGetPreConfig`: OperationResponseWizardVlanPreConfigOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.CheckNetworkWizardParamAndGetPreConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckNetworkWizardParamAndGetPreConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkWizardCreateVlanParamOpenApiVO** | [**NetworkWizardCreateVlanParamOpenApiVO**](NetworkWizardCreateVlanParamOpenApiVO.md) |  | 

### Return type

[**OperationResponseWizardVlanPreConfigOpenApiVO**](OperationResponseWizardVlanPreConfigOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckNetworkWizardParamWhenCreate

> OperationResponseLanNetworkQueryOpenApiV3VO CheckNetworkWizardParamWhenCreate(ctx, omadacId, siteId).NetworkWizardVlanOpenApiVO(networkWizardVlanOpenApiVO).Execute()

Check params when creating surveillance network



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
	networkWizardVlanOpenApiVO := *openapiclient.NewNetworkWizardVlanOpenApiVO(int32(123), "Name_example") // NetworkWizardVlanOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.CheckNetworkWizardParamWhenCreate(context.Background(), omadacId, siteId).NetworkWizardVlanOpenApiVO(networkWizardVlanOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.CheckNetworkWizardParamWhenCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckNetworkWizardParamWhenCreate`: OperationResponseLanNetworkQueryOpenApiV3VO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.CheckNetworkWizardParamWhenCreate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckNetworkWizardParamWhenCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkWizardVlanOpenApiVO** | [**NetworkWizardVlanOpenApiVO**](NetworkWizardVlanOpenApiVO.md) |  | 

### Return type

[**OperationResponseLanNetworkQueryOpenApiV3VO**](OperationResponseLanNetworkQueryOpenApiV3VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CheckNetworkWizardPortBindingParam

> OperationResponseListCheckFailedDeviceInfoForVlanVO CheckNetworkWizardPortBindingParam(ctx, omadacId, siteId).WizardSelectPortBindingVO(wizardSelectPortBindingVO).Execute()

Check selected ports when creating surveillance network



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
	wizardSelectPortBindingVO := *openapiclient.NewWizardSelectPortBindingVO(int32(123), int32(123)) // WizardSelectPortBindingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.CheckNetworkWizardPortBindingParam(context.Background(), omadacId, siteId).WizardSelectPortBindingVO(wizardSelectPortBindingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.CheckNetworkWizardPortBindingParam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckNetworkWizardPortBindingParam`: OperationResponseListCheckFailedDeviceInfoForVlanVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.CheckNetworkWizardPortBindingParam`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCheckNetworkWizardPortBindingParamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **wizardSelectPortBindingVO** | [**WizardSelectPortBindingVO**](WizardSelectPortBindingVO.md) |  | 

### Return type

[**OperationResponseListCheckFailedDeviceInfoForVlanVO**](OperationResponseListCheckFailedDeviceInfoForVlanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ConfirmNetworkWizardParam

> OperationResponseVlanNetworkIdListVO ConfirmNetworkWizardParam(ctx, omadacId, siteId).NetworkWizardCreateVlanParamOpenApiVO(networkWizardCreateVlanParamOpenApiVO).Execute()

Confirm create surveillance network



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
	networkWizardCreateVlanParamOpenApiVO := *openapiclient.NewNetworkWizardCreateVlanParamOpenApiVO(*openapiclient.NewWizardSelectPortBindingBriefVO(), *openapiclient.NewNetworkWizardVlanOpenApiVO(int32(123), "Name_example")) // NetworkWizardCreateVlanParamOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.ConfirmNetworkWizardParam(context.Background(), omadacId, siteId).NetworkWizardCreateVlanParamOpenApiVO(networkWizardCreateVlanParamOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.ConfirmNetworkWizardParam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ConfirmNetworkWizardParam`: OperationResponseVlanNetworkIdListVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.ConfirmNetworkWizardParam`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiConfirmNetworkWizardParamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkWizardCreateVlanParamOpenApiVO** | [**NetworkWizardCreateVlanParamOpenApiVO**](NetworkWizardCreateVlanParamOpenApiVO.md) |  | 

### Return type

[**OperationResponseVlanNetworkIdListVO**](OperationResponseVlanNetworkIdListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAvailableVlan

> OperationResponseAvailableVlanVO GetAvailableVlan(ctx, omadacId, siteId).Execute()

Get available VLAN when creating surveillance network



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
	resp, r, err := apiClient.QuickActionAPI.GetAvailableVlan(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetAvailableVlan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAvailableVlan`: OperationResponseAvailableVlanVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetAvailableVlan`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAvailableVlanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseAvailableVlanVO**](OperationResponseAvailableVlanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNetworkWizardAutoEffectDevices

> OperationResponseAutoEffectDevicesForVlanVO GetNetworkWizardAutoEffectDevices(ctx, omadacId, siteId).NetworkWizardVlanOpenApiVO(networkWizardVlanOpenApiVO).Execute()

Query auto effect devices when creating surveillance network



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
	networkWizardVlanOpenApiVO := *openapiclient.NewNetworkWizardVlanOpenApiVO(int32(123), "Name_example") // NetworkWizardVlanOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.GetNetworkWizardAutoEffectDevices(context.Background(), omadacId, siteId).NetworkWizardVlanOpenApiVO(networkWizardVlanOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetNetworkWizardAutoEffectDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNetworkWizardAutoEffectDevices`: OperationResponseAutoEffectDevicesForVlanVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetNetworkWizardAutoEffectDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNetworkWizardAutoEffectDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **networkWizardVlanOpenApiVO** | [**NetworkWizardVlanOpenApiVO**](NetworkWizardVlanOpenApiVO.md) |  | 

### Return type

[**OperationResponseAutoEffectDevicesForVlanVO**](OperationResponseAutoEffectDevicesForVlanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNetworkWizardDefaultNetwork

> OperationResponseLanNetworkOpenApiVO GetNetworkWizardDefaultNetwork(ctx, omadacId, siteId).Execute()

Get default network of the network wizard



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
	resp, r, err := apiClient.QuickActionAPI.GetNetworkWizardDefaultNetwork(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetNetworkWizardDefaultNetwork``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNetworkWizardDefaultNetwork`: OperationResponseLanNetworkOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetNetworkWizardDefaultNetwork`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNetworkWizardDefaultNetworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseLanNetworkOpenApiVO**](OperationResponseLanNetworkOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNetworkWizardDevicePortsInfo

> OperationResponseListSelectDeviceForVlanVO GetNetworkWizardDevicePortsInfo(ctx, omadacId, siteId).SelectMacsWithVlanVO(selectMacsWithVlanVO).Execute()

Query the port information of the selected devices when creating network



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
	selectMacsWithVlanVO := *openapiclient.NewSelectMacsWithVlanVO([]string{"Macs_example"}, int32(123)) // SelectMacsWithVlanVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.GetNetworkWizardDevicePortsInfo(context.Background(), omadacId, siteId).SelectMacsWithVlanVO(selectMacsWithVlanVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetNetworkWizardDevicePortsInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNetworkWizardDevicePortsInfo`: OperationResponseListSelectDeviceForVlanVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetNetworkWizardDevicePortsInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNetworkWizardDevicePortsInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **selectMacsWithVlanVO** | [**SelectMacsWithVlanVO**](SelectMacsWithVlanVO.md) |  | 

### Return type

[**OperationResponseListSelectDeviceForVlanVO**](OperationResponseListSelectDeviceForVlanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNetworkWizardStackPortsInfo

> OperationResponseListSelectStackForVlanVO GetNetworkWizardStackPortsInfo(ctx, omadacId, siteId).SelectStacksWithVlanVO(selectStacksWithVlanVO).Execute()

Query the port information of the selected stacks when creating network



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
	selectStacksWithVlanVO := *openapiclient.NewSelectStacksWithVlanVO([]string{"StackIds_example"}, int32(123)) // SelectStacksWithVlanVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.GetNetworkWizardStackPortsInfo(context.Background(), omadacId, siteId).SelectStacksWithVlanVO(selectStacksWithVlanVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetNetworkWizardStackPortsInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNetworkWizardStackPortsInfo`: OperationResponseListSelectStackForVlanVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetNetworkWizardStackPortsInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNetworkWizardStackPortsInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **selectStacksWithVlanVO** | [**SelectStacksWithVlanVO**](SelectStacksWithVlanVO.md) |  | 

### Return type

[**OperationResponseListSelectStackForVlanVO**](OperationResponseListSelectStackForVlanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNetworkWizardSupportVlanDevices

> OperationResponseGridVODeviceVO GetNetworkWizardSupportVlanDevices(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get device list that can be DHCP server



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
	resp, r, err := apiClient.QuickActionAPI.GetNetworkWizardSupportVlanDevices(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetNetworkWizardSupportVlanDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNetworkWizardSupportVlanDevices`: OperationResponseGridVODeviceVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetNetworkWizardSupportVlanDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNetworkWizardSupportVlanDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVODeviceVO**](OperationResponseGridVODeviceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSurveillanceDefaultNetworkName

> OperationResponseString GetSurveillanceDefaultNetworkName(ctx, omadacId, siteId).Execute()

Obtain the default name of the surveillance network(surveillance Network_1,_2...)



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
	resp, r, err := apiClient.QuickActionAPI.GetSurveillanceDefaultNetworkName(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetSurveillanceDefaultNetworkName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSurveillanceDefaultNetworkName`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetSurveillanceDefaultNetworkName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSurveillanceDefaultNetworkNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSurveillanceLinkedDevices

> OperationResponseQueryDeviceListVO GetSurveillanceLinkedDevices(ctx, omadacId, siteId).QueryDeviceListVO(queryDeviceListVO).Execute()

Obtain the devices that are connected to the surveillance equipment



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
	queryDeviceListVO := *openapiclient.NewQueryDeviceListVO() // QueryDeviceListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.QuickActionAPI.GetSurveillanceLinkedDevices(context.Background(), omadacId, siteId).QueryDeviceListVO(queryDeviceListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `QuickActionAPI.GetSurveillanceLinkedDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSurveillanceLinkedDevices`: OperationResponseQueryDeviceListVO
	fmt.Fprintf(os.Stdout, "Response from `QuickActionAPI.GetSurveillanceLinkedDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSurveillanceLinkedDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queryDeviceListVO** | [**QueryDeviceListVO**](QueryDeviceListVO.md) |  | 

### Return type

[**OperationResponseQueryDeviceListVO**](OperationResponseQueryDeviceListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

