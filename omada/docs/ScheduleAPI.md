# ScheduleAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddPortScheduleByVersionHeader**](ScheduleAPI.md#addportschedulebyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules | Create new PoE or port status schedule V2
[**CreatePoeSchedule**](ScheduleAPI.md#createpoeschedule) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/poe-schedules | Create new PoE Schedule
[**CreateRebootSchedule1**](ScheduleAPI.md#createrebootschedule1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/reboot-schedules | Create new reboot schedule
[**CreateUpgradeSchedule**](ScheduleAPI.md#createupgradeschedule) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/upgrade-schedules | Create new upgrade schedule
[**DeletePoeSchedule**](ScheduleAPI.md#deletepoeschedule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/poe-schedules/{poeScheduleId} | Delete PoE Schedule
[**DeletePortSchedule**](ScheduleAPI.md#deleteportschedule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules/{portScheduleId} | Delete Port Schedule
[**DeleteRebootSchedule**](ScheduleAPI.md#deleterebootschedule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/reboot-schedules/{rebootScheduleId} | Delete reboot schedule
[**DeleteUpgradeSchedule**](ScheduleAPI.md#deleteupgradeschedule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/upgrade-schedules/{upgradeScheduleId} | Delete upgrade schedule
[**GetPoePortsList**](ScheduleAPI.md#getpoeportslist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/poe-ports | Get PoE ports list
[**GetPoeScheduleList**](ScheduleAPI.md#getpoeschedulelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/poe-schedules | Get PoE schedule list
[**GetPortScheduleListV2ByVersionHeader**](ScheduleAPI.md#getportschedulelistv2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules | Get port schedule list V2
[**GetPortSchedulePorts**](ScheduleAPI.md#getportscheduleports) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/port-status-ports | Get device ports list supporting port schedule
[**GetPortSchedulePortsV2**](ScheduleAPI.md#getportscheduleportsv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules/type/{portScheduleType}/ports | Get PoE or port status ports list
[**GetRebootScheduleList1**](ScheduleAPI.md#getrebootschedulelist1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/reboot-schedules | Get reboot schedule list
[**GetUpgradeScheduleList**](ScheduleAPI.md#getupgradeschedulelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/upgrade-schedules | Get upgrade schedule list
[**ModifyPoeSchedule**](ScheduleAPI.md#modifypoeschedule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/poe-schedules/{poeScheduleId} | Modify PoE Schedule
[**ModifyPortSchedule**](ScheduleAPI.md#modifyportschedule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules/{portScheduleId} | Modify Port Schedule
[**ModifyPortScheduleV2**](ScheduleAPI.md#modifyportschedulev2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules/type/{portScheduleType}/{portScheduleId} | Modify PoE or port status schedule
[**ModifyRebootSchedule**](ScheduleAPI.md#modifyrebootschedule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/reboot-schedules/{rebootScheduleId} | Modify reboot schedule
[**ModifyUpgradeSchedule**](ScheduleAPI.md#modifyupgradeschedule) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/upgrade-schedules/{upgradeScheduleId} | Modify upgrade schedule
[**RemovePortSchedule**](ScheduleAPI.md#removeportschedule) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/port-schedules/type/{portScheduleType}/{portScheduleId} | Delete PoE or port status schedule



## AddPortScheduleByVersionHeader

> OperationResponseResponseIdVO AddPortScheduleByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).PortOrPoeScheduleOpenApiVO(portOrPoeScheduleOpenApiVO).Execute()

Create new PoE or port status schedule V2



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
	portOrPoeScheduleOpenApiVO := *openapiclient.NewPortOrPoeScheduleOpenApiVO("Name_example", map[string][]int32{"key": []int32{int32(123)}}, int32(123), false) // PortOrPoeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.AddPortScheduleByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).PortOrPoeScheduleOpenApiVO(portOrPoeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.AddPortScheduleByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddPortScheduleByVersionHeader`: OperationResponseResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.AddPortScheduleByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddPortScheduleByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **portOrPoeScheduleOpenApiVO** | [**PortOrPoeScheduleOpenApiVO**](PortOrPoeScheduleOpenApiVO.md) |  | 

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


## CreatePoeSchedule

> OperationResponseWithoutResult CreatePoeSchedule(ctx, omadacId, siteId).PoeScheduleOpenApiVO(poeScheduleOpenApiVO).Execute()

Create new PoE Schedule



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
	poeScheduleOpenApiVO := *openapiclient.NewPoeScheduleOpenApiVO("Name_example", map[string][]int32{"key": []int32{int32(123)}}, false, "TurnOnTime_example") // PoeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.CreatePoeSchedule(context.Background(), omadacId, siteId).PoeScheduleOpenApiVO(poeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.CreatePoeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePoeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.CreatePoeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreatePoeScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **poeScheduleOpenApiVO** | [**PoeScheduleOpenApiVO**](PoeScheduleOpenApiVO.md) |  | 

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


## CreateRebootSchedule1

> OperationResponseWithoutResult CreateRebootSchedule1(ctx, omadacId, siteId).RebootScheduleOpenApiVO(rebootScheduleOpenApiVO).Execute()

Create new reboot schedule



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
	rebootScheduleOpenApiVO := *openapiclient.NewRebootScheduleOpenApiVO([]string{"DeviceMacs_example"}, "Name_example", false, *openapiclient.NewRebootScheduleTimeOpenApiVO(int32(123), int32(123), int32(123))) // RebootScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.CreateRebootSchedule1(context.Background(), omadacId, siteId).RebootScheduleOpenApiVO(rebootScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.CreateRebootSchedule1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateRebootSchedule1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.CreateRebootSchedule1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateRebootSchedule1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **rebootScheduleOpenApiVO** | [**RebootScheduleOpenApiVO**](RebootScheduleOpenApiVO.md) |  | 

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


## CreateUpgradeSchedule

> OperationResponseWithoutResult CreateUpgradeSchedule(ctx, omadacId, siteId).UpgradeScheduleOpenApiVO(upgradeScheduleOpenApiVO).Execute()

Create new upgrade schedule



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
	upgradeScheduleOpenApiVO := *openapiclient.NewUpgradeScheduleOpenApiVO([]string{"DeviceMacs_example"}, "Name_example", false, int32(123)) // UpgradeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.CreateUpgradeSchedule(context.Background(), omadacId, siteId).UpgradeScheduleOpenApiVO(upgradeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.CreateUpgradeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateUpgradeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.CreateUpgradeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateUpgradeScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **upgradeScheduleOpenApiVO** | [**UpgradeScheduleOpenApiVO**](UpgradeScheduleOpenApiVO.md) |  | 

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


## DeletePoeSchedule

> OperationResponseWithoutResult DeletePoeSchedule(ctx, omadacId, siteId, poeScheduleId).Execute()

Delete PoE Schedule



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
	poeScheduleId := "poeScheduleId_example" // string | PoE Schedule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.DeletePoeSchedule(context.Background(), omadacId, siteId, poeScheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.DeletePoeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePoeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.DeletePoeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**poeScheduleId** | **string** | PoE Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePoeScheduleRequest struct via the builder pattern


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


## DeletePortSchedule

> OperationResponseWithoutResult DeletePortSchedule(ctx, omadacId, siteId, portScheduleId).Execute()

Delete Port Schedule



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
	portScheduleId := "portScheduleId_example" // string | Port Schedule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.DeletePortSchedule(context.Background(), omadacId, siteId, portScheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.DeletePortSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePortSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.DeletePortSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**portScheduleId** | **string** | Port Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePortScheduleRequest struct via the builder pattern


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


## DeleteRebootSchedule

> OperationResponseWithoutResult DeleteRebootSchedule(ctx, omadacId, siteId, rebootScheduleId).Execute()

Delete reboot schedule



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
	rebootScheduleId := "rebootScheduleId_example" // string | Reboot Schedule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.DeleteRebootSchedule(context.Background(), omadacId, siteId, rebootScheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.DeleteRebootSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteRebootSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.DeleteRebootSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**rebootScheduleId** | **string** | Reboot Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRebootScheduleRequest struct via the builder pattern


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


## DeleteUpgradeSchedule

> OperationResponseWithoutResult DeleteUpgradeSchedule(ctx, omadacId, siteId, upgradeScheduleId).Execute()

Delete upgrade schedule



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
	upgradeScheduleId := "upgradeScheduleId_example" // string | Upgrade Schedule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.DeleteUpgradeSchedule(context.Background(), omadacId, siteId, upgradeScheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.DeleteUpgradeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteUpgradeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.DeleteUpgradeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**upgradeScheduleId** | **string** | Upgrade Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteUpgradeScheduleRequest struct via the builder pattern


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


## GetPoePortsList

> OperationResponseListPoeDeviceDetail GetPoePortsList(ctx, omadacId, siteId).Execute()

Get PoE ports list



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
	resp, r, err := apiClient.ScheduleAPI.GetPoePortsList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetPoePortsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPoePortsList`: OperationResponseListPoeDeviceDetail
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetPoePortsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPoePortsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListPoeDeviceDetail**](OperationResponseListPoeDeviceDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPoeScheduleList

> OperationResponseGridVOPoeScheduleQueryOpenApiVO GetPoeScheduleList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get PoE schedule list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.GetPoeScheduleList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetPoeScheduleList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPoeScheduleList`: OperationResponseGridVOPoeScheduleQueryOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetPoeScheduleList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPoeScheduleListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOPoeScheduleQueryOpenApiVO**](OperationResponseGridVOPoeScheduleQueryOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPortScheduleListV2ByVersionHeader

> OperationResponseListPortOrPoeScheduleQueryOpenApiVO GetPortScheduleListV2ByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get port schedule list V2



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.GetPortScheduleListV2ByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetPortScheduleListV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortScheduleListV2ByVersionHeader`: OperationResponseListPortOrPoeScheduleQueryOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetPortScheduleListV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortScheduleListV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListPortOrPoeScheduleQueryOpenApiVO**](OperationResponseListPortOrPoeScheduleQueryOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPortSchedulePorts

> OperationResponseListPortDeviceDetail GetPortSchedulePorts(ctx, omadacId, siteId).Execute()

Get device ports list supporting port schedule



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
	resp, r, err := apiClient.ScheduleAPI.GetPortSchedulePorts(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetPortSchedulePorts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortSchedulePorts`: OperationResponseListPortDeviceDetail
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetPortSchedulePorts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortSchedulePortsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListPortDeviceDetail**](OperationResponseListPortDeviceDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPortSchedulePortsV2

> OperationResponseResponseDataVODevicePortToApplyTheSchedule GetPortSchedulePortsV2(ctx, omadacId, siteId, portScheduleType).Execute()

Get PoE or port status ports list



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
	portScheduleType := "portScheduleType_example" // string | Port Schedule Type. 0: poe; 1: port status

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.GetPortSchedulePortsV2(context.Background(), omadacId, siteId, portScheduleType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetPortSchedulePortsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortSchedulePortsV2`: OperationResponseResponseDataVODevicePortToApplyTheSchedule
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetPortSchedulePortsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**portScheduleType** | **string** | Port Schedule Type. 0: poe; 1: port status | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortSchedulePortsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseResponseDataVODevicePortToApplyTheSchedule**](OperationResponseResponseDataVODevicePortToApplyTheSchedule.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRebootScheduleList1

> OperationResponseListRebootScheduleQueryOpenApiVO GetRebootScheduleList1(ctx, omadacId, siteId).Execute()

Get reboot schedule list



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
	resp, r, err := apiClient.ScheduleAPI.GetRebootScheduleList1(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetRebootScheduleList1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRebootScheduleList1`: OperationResponseListRebootScheduleQueryOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetRebootScheduleList1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRebootScheduleList1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListRebootScheduleQueryOpenApiVO**](OperationResponseListRebootScheduleQueryOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUpgradeScheduleList

> OperationResponseListUpgradeScheduleQueryOpenApiVO GetUpgradeScheduleList(ctx, omadacId, siteId).Execute()

Get upgrade schedule list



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
	resp, r, err := apiClient.ScheduleAPI.GetUpgradeScheduleList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.GetUpgradeScheduleList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUpgradeScheduleList`: OperationResponseListUpgradeScheduleQueryOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.GetUpgradeScheduleList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUpgradeScheduleListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListUpgradeScheduleQueryOpenApiVO**](OperationResponseListUpgradeScheduleQueryOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyPoeSchedule

> OperationResponseWithoutResult ModifyPoeSchedule(ctx, omadacId, siteId, poeScheduleId).PoeScheduleOpenApiVO(poeScheduleOpenApiVO).Execute()

Modify PoE Schedule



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
	poeScheduleId := "poeScheduleId_example" // string | PoE Schedule ID
	poeScheduleOpenApiVO := *openapiclient.NewPoeScheduleOpenApiVO("Name_example", map[string][]int32{"key": []int32{int32(123)}}, false, "TurnOnTime_example") // PoeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.ModifyPoeSchedule(context.Background(), omadacId, siteId, poeScheduleId).PoeScheduleOpenApiVO(poeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.ModifyPoeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPoeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.ModifyPoeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**poeScheduleId** | **string** | PoE Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPoeScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **poeScheduleOpenApiVO** | [**PoeScheduleOpenApiVO**](PoeScheduleOpenApiVO.md) |  | 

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


## ModifyPortSchedule

> OperationResponseWithoutResult ModifyPortSchedule(ctx, omadacId, siteId, portScheduleId).PortScheduleOpenApiVO(portScheduleOpenApiVO).Execute()

Modify Port Schedule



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
	portScheduleId := "portScheduleId_example" // string | Port Schedule ID
	portScheduleOpenApiVO := *openapiclient.NewPortScheduleOpenApiVO("Name_example", map[string][]int32{"key": []int32{int32(123)}}, false, "TurnOnTime_example") // PortScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.ModifyPortSchedule(context.Background(), omadacId, siteId, portScheduleId).PortScheduleOpenApiVO(portScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.ModifyPortSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPortSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.ModifyPortSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**portScheduleId** | **string** | Port Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPortScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **portScheduleOpenApiVO** | [**PortScheduleOpenApiVO**](PortScheduleOpenApiVO.md) |  | 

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


## ModifyPortScheduleV2

> OperationResponseWithoutResult ModifyPortScheduleV2(ctx, omadacId, siteId, portScheduleType, portScheduleId).PortOrPoeScheduleOpenApiVO(portOrPoeScheduleOpenApiVO).Execute()

Modify PoE or port status schedule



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
	portScheduleType := "portScheduleType_example" // string | Port Schedule Type. 0: poe; 1: port status
	portScheduleId := "portScheduleId_example" // string | Port Schedule ID
	portOrPoeScheduleOpenApiVO := *openapiclient.NewPortOrPoeScheduleOpenApiVO("Name_example", map[string][]int32{"key": []int32{int32(123)}}, int32(123), false) // PortOrPoeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.ModifyPortScheduleV2(context.Background(), omadacId, siteId, portScheduleType, portScheduleId).PortOrPoeScheduleOpenApiVO(portOrPoeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.ModifyPortScheduleV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPortScheduleV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.ModifyPortScheduleV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**portScheduleType** | **string** | Port Schedule Type. 0: poe; 1: port status | 
**portScheduleId** | **string** | Port Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPortScheduleV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **portOrPoeScheduleOpenApiVO** | [**PortOrPoeScheduleOpenApiVO**](PortOrPoeScheduleOpenApiVO.md) |  | 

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


## ModifyRebootSchedule

> OperationResponseWithoutResult ModifyRebootSchedule(ctx, omadacId, siteId, rebootScheduleId).RebootScheduleOpenApiVO(rebootScheduleOpenApiVO).Execute()

Modify reboot schedule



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
	rebootScheduleId := "rebootScheduleId_example" // string | Reboot Schedule ID
	rebootScheduleOpenApiVO := *openapiclient.NewRebootScheduleOpenApiVO([]string{"DeviceMacs_example"}, "Name_example", false, *openapiclient.NewRebootScheduleTimeOpenApiVO(int32(123), int32(123), int32(123))) // RebootScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.ModifyRebootSchedule(context.Background(), omadacId, siteId, rebootScheduleId).RebootScheduleOpenApiVO(rebootScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.ModifyRebootSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyRebootSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.ModifyRebootSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**rebootScheduleId** | **string** | Reboot Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyRebootScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **rebootScheduleOpenApiVO** | [**RebootScheduleOpenApiVO**](RebootScheduleOpenApiVO.md) |  | 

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


## ModifyUpgradeSchedule

> OperationResponseWithoutResult ModifyUpgradeSchedule(ctx, omadacId, siteId, upgradeScheduleId).UpgradeScheduleOpenApiVO(upgradeScheduleOpenApiVO).Execute()

Modify upgrade schedule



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
	upgradeScheduleId := "upgradeScheduleId_example" // string | Upgrade Schedule ID
	upgradeScheduleOpenApiVO := *openapiclient.NewUpgradeScheduleOpenApiVO([]string{"DeviceMacs_example"}, "Name_example", false, int32(123)) // UpgradeScheduleOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.ModifyUpgradeSchedule(context.Background(), omadacId, siteId, upgradeScheduleId).UpgradeScheduleOpenApiVO(upgradeScheduleOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.ModifyUpgradeSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyUpgradeSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.ModifyUpgradeSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**upgradeScheduleId** | **string** | Upgrade Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyUpgradeScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **upgradeScheduleOpenApiVO** | [**UpgradeScheduleOpenApiVO**](UpgradeScheduleOpenApiVO.md) |  | 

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


## RemovePortSchedule

> OperationResponseWithoutResult RemovePortSchedule(ctx, omadacId, siteId, portScheduleType, portScheduleId).Execute()

Delete PoE or port status schedule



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
	portScheduleType := "portScheduleType_example" // string | Port Schedule Type. 0: poe; 1: port status
	portScheduleId := "portScheduleId_example" // string | Port Schedule ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduleAPI.RemovePortSchedule(context.Background(), omadacId, siteId, portScheduleType, portScheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduleAPI.RemovePortSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemovePortSchedule`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `ScheduleAPI.RemovePortSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**portScheduleType** | **string** | Port Schedule Type. 0: poe; 1: port status | 
**portScheduleId** | **string** | Port Schedule ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemovePortScheduleRequest struct via the builder pattern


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

