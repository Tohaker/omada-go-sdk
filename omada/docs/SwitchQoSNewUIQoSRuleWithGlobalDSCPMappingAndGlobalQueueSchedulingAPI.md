# SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateQosRule**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#createqosrule) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule | Create switch QoS rule
[**DeleteQosRule**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#deleteqosrule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/{qosRuleId} | Delete switch QoS rule
[**GetAllSelectableDevices**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getallselectabledevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/selectable-devices/all | Get switch QoS all selectable device&#39;s MAC
[**GetDscpMapping**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getdscpmapping) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/dscp-mapping | Get switch QoS DSCP mapping
[**GetOswQosMode**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getoswqosmode) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-mode | Get switch QoS mode
[**GetQosRules**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getqosrules) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule | Get switch QoS rules
[**GetSchedulerMapping**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getschedulermapping) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/scheduler-mapping | Get switch QoS queue scheduling
[**GetSelectableDevices**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getselectabledevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/selectable-devices | Get switch QoS selectable devices
[**GetSelectedDeviceBriefInfo**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getselecteddevicebriefinfo) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/device-info | Query switch QoS selected device brief info
[**GetUpgradableDevices**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#getupgradabledevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/upgradable-devices | Get switch QoS upgradable devices
[**ModifyDscpMapping**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifydscpmapping) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/dscp-mapping | Modify switch QoS DSCP mapping
[**ModifyOswQosMode**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifyoswqosmode) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-mode | Modify switch QoS mode
[**ModifyQosRule**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifyqosrule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/{qosRuleId} | Modify switch QoS rule
[**ModifyQosRuleStatus**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifyqosrulestatus) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/status/{qosRuleId} | Modify switch QoS rule&#39;s status
[**ModifyRuleIndex**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifyruleindex) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/modify-index | Drag and sort the QoS rules.
[**ModifySchedulerMapping**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#modifyschedulermapping) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/qos-rule/scheduler-mapping | Modify switch QoS queue scheduling
[**SortRuleIndex**](SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.md#sortruleindex) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switch-qos/index | Drag and sort the QoS rules



## CreateQosRule

> OperationResponseCreateQosRuleResVO CreateQosRule(ctx, omadacId, siteId).OswQosRuleVO(oswQosRuleVO).Execute()

Create switch QoS rule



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
	oswQosRuleVO := *openapiclient.NewOswQosRuleVO([]int32{int32(123)}, "Name_example", int32(123), false, int32(123)) // OswQosRuleVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.CreateQosRule(context.Background(), omadacId, siteId).OswQosRuleVO(oswQosRuleVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.CreateQosRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateQosRule`: OperationResponseCreateQosRuleResVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.CreateQosRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateQosRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswQosRuleVO** | [**OswQosRuleVO**](OswQosRuleVO.md) |  | 

### Return type

[**OperationResponseCreateQosRuleResVO**](OperationResponseCreateQosRuleResVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteQosRule

> OperationResponseOswQosRuleResultVO DeleteQosRule(ctx, omadacId, siteId, qosRuleId).Execute()

Delete switch QoS rule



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
	qosRuleId := "qosRuleId_example" // string | qosRuleId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.DeleteQosRule(context.Background(), omadacId, siteId, qosRuleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.DeleteQosRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteQosRule`: OperationResponseOswQosRuleResultVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.DeleteQosRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**qosRuleId** | **string** | qosRuleId | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteQosRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswQosRuleResultVO**](OperationResponseOswQosRuleResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAllSelectableDevices

> OperationResponseOswMacListVO GetAllSelectableDevices(ctx, omadacId, siteId).RuleType(ruleType).NetworkId(networkId).Execute()

Get switch QoS all selectable device's MAC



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
	ruleType := int32(56) // int32 | The type of QoS rule, 0:Network, 1:Port, 2:Custom
	networkId := "networkId_example" // string | Network ID (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetAllSelectableDevices(context.Background(), omadacId, siteId).RuleType(ruleType).NetworkId(networkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetAllSelectableDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllSelectableDevices`: OperationResponseOswMacListVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetAllSelectableDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllSelectableDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ruleType** | **int32** | The type of QoS rule, 0:Network, 1:Port, 2:Custom | 
 **networkId** | **string** | Network ID | 

### Return type

[**OperationResponseOswMacListVO**](OperationResponseOswMacListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDscpMapping

> OperationResponseDscpMappingVO GetDscpMapping(ctx, omadacId, siteId).Execute()

Get switch QoS DSCP mapping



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
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetDscpMapping(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetDscpMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDscpMapping`: OperationResponseDscpMappingVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetDscpMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDscpMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDscpMappingVO**](OperationResponseDscpMappingVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswQosMode

> OperationResponseOswQosModeVO GetOswQosMode(ctx, omadacId, siteId).Execute()

Get switch QoS mode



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
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetOswQosMode(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetOswQosMode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswQosMode`: OperationResponseOswQosModeVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetOswQosMode`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswQosModeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseOswQosModeVO**](OperationResponseOswQosModeVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetQosRules

> OperationResponseGridVOOswQosRuleVO GetQosRules(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get switch QoS rules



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetQosRules(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetQosRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetQosRules`: OperationResponseGridVOOswQosRuleVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetQosRules`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetQosRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field  | 

### Return type

[**OperationResponseGridVOOswQosRuleVO**](OperationResponseGridVOOswQosRuleVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSchedulerMapping

> OperationResponseQueueSchedulerMappingVO GetSchedulerMapping(ctx, omadacId, siteId).Execute()

Get switch QoS queue scheduling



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
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSchedulerMapping(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSchedulerMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSchedulerMapping`: OperationResponseQueueSchedulerMappingVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSchedulerMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSchedulerMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseQueueSchedulerMappingVO**](OperationResponseQueueSchedulerMappingVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSelectableDevices

> OperationResponseGridVOOswDetailVO GetSelectableDevices(ctx, omadacId, siteId).RuleType(ruleType).Page(page).PageSize(pageSize).NetworkId(networkId).Execute()

Get switch QoS selectable devices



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
	ruleType := int32(56) // int32 | The type of QoS rule, 0:Network, 1:Port, 2:Custom
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	networkId := "networkId_example" // string | Network ID (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectableDevices(context.Background(), omadacId, siteId).RuleType(ruleType).Page(page).PageSize(pageSize).NetworkId(networkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectableDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSelectableDevices`: OperationResponseGridVOOswDetailVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectableDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSelectableDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ruleType** | **int32** | The type of QoS rule, 0:Network, 1:Port, 2:Custom | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **networkId** | **string** | Network ID | 

### Return type

[**OperationResponseGridVOOswDetailVO**](OperationResponseGridVOOswDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSelectedDeviceBriefInfo

> OperationResponseListSelectedOswBriefVO GetSelectedDeviceBriefInfo(ctx, omadacId, siteId).OswMacListVO(oswMacListVO).Execute()

Query switch QoS selected device brief info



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
	oswMacListVO := *openapiclient.NewOswMacListVO([]string{"SwitchMacList_example"}) // OswMacListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectedDeviceBriefInfo(context.Background(), omadacId, siteId).OswMacListVO(oswMacListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectedDeviceBriefInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSelectedDeviceBriefInfo`: OperationResponseListSelectedOswBriefVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetSelectedDeviceBriefInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSelectedDeviceBriefInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswMacListVO** | [**OswMacListVO**](OswMacListVO.md) |  | 

### Return type

[**OperationResponseListSelectedOswBriefVO**](OperationResponseListSelectedOswBriefVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUpgradableDevices

> OperationResponseListSelectedOswBriefVO GetUpgradableDevices(ctx, omadacId, siteId).Execute()

Get switch QoS upgradable devices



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
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetUpgradableDevices(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetUpgradableDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUpgradableDevices`: OperationResponseListSelectedOswBriefVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.GetUpgradableDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUpgradableDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListSelectedOswBriefVO**](OperationResponseListSelectedOswBriefVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyDscpMapping

> OperationResponseWithoutResult ModifyDscpMapping(ctx, omadacId, siteId).DscpMappingVO(dscpMappingVO).Execute()

Modify switch QoS DSCP mapping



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
	dscpMappingVO := *openapiclient.NewDscpMappingVO(map[string][]int32{"key": []int32{int32(123)}}) // DscpMappingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyDscpMapping(context.Background(), omadacId, siteId).DscpMappingVO(dscpMappingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyDscpMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyDscpMapping`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyDscpMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyDscpMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dscpMappingVO** | [**DscpMappingVO**](DscpMappingVO.md) |  | 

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


## ModifyOswQosMode

> OperationResponse ModifyOswQosMode(ctx, omadacId, siteId).OswQosModeVO(oswQosModeVO).Execute()

Modify switch QoS mode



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
	oswQosModeVO := *openapiclient.NewOswQosModeVO() // OswQosModeVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyOswQosMode(context.Background(), omadacId, siteId).OswQosModeVO(oswQosModeVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyOswQosMode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOswQosMode`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyOswQosMode`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyOswQosModeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswQosModeVO** | [**OswQosModeVO**](OswQosModeVO.md) |  | 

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


## ModifyQosRule

> OperationResponseOswQosRuleResultVO ModifyQosRule(ctx, omadacId, siteId, qosRuleId).OswQosRuleVO(oswQosRuleVO).Execute()

Modify switch QoS rule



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
	qosRuleId := "qosRuleId_example" // string | qosRuleId
	oswQosRuleVO := *openapiclient.NewOswQosRuleVO([]int32{int32(123)}, "Name_example", int32(123), false, int32(123)) // OswQosRuleVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRule(context.Background(), omadacId, siteId, qosRuleId).OswQosRuleVO(oswQosRuleVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyQosRule`: OperationResponseOswQosRuleResultVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**qosRuleId** | **string** | qosRuleId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyQosRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswQosRuleVO** | [**OswQosRuleVO**](OswQosRuleVO.md) |  | 

### Return type

[**OperationResponseOswQosRuleResultVO**](OperationResponseOswQosRuleResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyQosRuleStatus

> OperationResponseOswQosRuleResultVO ModifyQosRuleStatus(ctx, omadacId, siteId, qosRuleId).OswQosRuleStatusVO(oswQosRuleStatusVO).Execute()

Modify switch QoS rule's status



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
	qosRuleId := "qosRuleId_example" // string | qosRuleId
	oswQosRuleStatusVO := *openapiclient.NewOswQosRuleStatusVO(false) // OswQosRuleStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRuleStatus(context.Background(), omadacId, siteId, qosRuleId).OswQosRuleStatusVO(oswQosRuleStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRuleStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyQosRuleStatus`: OperationResponseOswQosRuleResultVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyQosRuleStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**qosRuleId** | **string** | qosRuleId | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyQosRuleStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswQosRuleStatusVO** | [**OswQosRuleStatusVO**](OswQosRuleStatusVO.md) |  | 

### Return type

[**OperationResponseOswQosRuleResultVO**](OperationResponseOswQosRuleResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyRuleIndex

> OperationResponseOswQosRuleResultVO ModifyRuleIndex(ctx, omadacId, siteId).DragSortIndexVO(dragSortIndexVO).Execute()

Drag and sort the QoS rules.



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
	dragSortIndexVO := *openapiclient.NewDragSortIndexVO(map[string]int32{"key": int32(123)}) // DragSortIndexVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyRuleIndex(context.Background(), omadacId, siteId).DragSortIndexVO(dragSortIndexVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyRuleIndex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyRuleIndex`: OperationResponseOswQosRuleResultVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifyRuleIndex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyRuleIndexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dragSortIndexVO** | [**DragSortIndexVO**](DragSortIndexVO.md) |  | 

### Return type

[**OperationResponseOswQosRuleResultVO**](OperationResponseOswQosRuleResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifySchedulerMapping

> OperationResponseWithoutResult ModifySchedulerMapping(ctx, omadacId, siteId).QueueSchedulerMappingVO(queueSchedulerMappingVO).Execute()

Modify switch QoS queue scheduling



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
	queueSchedulerMappingVO := *openapiclient.NewQueueSchedulerMappingVO("Id_example", []openapiclient.QueueScheduleConfigVO{*openapiclient.NewQueueScheduleConfigVO(int32(123), int32(123))}, "Name_example", int32(123)) // QueueSchedulerMappingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifySchedulerMapping(context.Background(), omadacId, siteId).QueueSchedulerMappingVO(queueSchedulerMappingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifySchedulerMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySchedulerMapping`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.ModifySchedulerMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySchedulerMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queueSchedulerMappingVO** | [**QueueSchedulerMappingVO**](QueueSchedulerMappingVO.md) |  | 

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


## SortRuleIndex

> OperationResponseOswQosRuleResultVO SortRuleIndex(ctx, omadacId, siteId).DragSortIndexVO(dragSortIndexVO).Execute()

Drag and sort the QoS rules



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
	dragSortIndexVO := *openapiclient.NewDragSortIndexVO(map[string]int32{"key": int32(123)}) // DragSortIndexVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.SortRuleIndex(context.Background(), omadacId, siteId).DragSortIndexVO(dragSortIndexVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.SortRuleIndex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SortRuleIndex`: OperationResponseOswQosRuleResultVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchQoSNewUIQoSRuleWithGlobalDSCPMappingAndGlobalQueueSchedulingAPI.SortRuleIndex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSortRuleIndexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **dragSortIndexVO** | [**DragSortIndexVO**](DragSortIndexVO.md) |  | 

### Return type

[**OperationResponseOswQosRuleResultVO**](OperationResponseOswQosRuleResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

