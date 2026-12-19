# FirmwareTasksAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteAdvancedTask**](FirmwareTasksAPI.md#deleteadvancedtask) | **Delete** /openapi/v1/{omadacId}/firmware/advance/task | Delete advanced task
[**ExecuteTaskNow**](FirmwareTasksAPI.md#executetasknow) | **Post** /openapi/v1/{omadacId}/firmware/task/do-now | Execute task now
[**ExistsUpdateTaskWithLocalFirmware**](FirmwareTasksAPI.md#existsupdatetaskwithlocalfirmware) | **Get** /openapi/v1/{omadacId}/firmware/task/local-firmware | Get whether there is any update task using local uploaded firmware
[**GetAdvancedTaskDetail**](FirmwareTasksAPI.md#getadvancedtaskdetail) | **Get** /openapi/v1/{omadacId}/firmware/advance/task | Get advanced task detail
[**GetControllerModelAll**](FirmwareTasksAPI.md#getcontrollermodelall) | **Get** /openapi/v1/{omadacId}/firmware/model/all | Get all model info of managed devices in the controller
[**GetEapAdvanceTaskStats**](FirmwareTasksAPI.md#geteapadvancetaskstats) | **Get** /openapi/v1/{omadacId}/firmware/advance/eap-tasks | Get EAP tasks statistics info in the controller
[**GetFirmwareBadTips**](FirmwareTasksAPI.md#getfirmwarebadtips) | **Get** /openapi/v1/{omadacId}/firmware/firmwares/bad/tips | Get critical/revoked firmware info in the controller
[**GetFirmwareHistoryInfo**](FirmwareTasksAPI.md#getfirmwarehistoryinfo) | **Post** /openapi/v1/{omadacId}/firmware/model/history | Query model firmware history information
[**GetFirmwareModelDevices**](FirmwareTasksAPI.md#getfirmwaremodeldevices) | **Get** /openapi/v1/{omadacId}/firmware/model/devices | Get device detail info of designated compound model
[**GetFirmwarePoolList**](FirmwareTasksAPI.md#getfirmwarepoollist) | **Get** /openapi/v1/{omadacId}/firmware/firmwares | Get firmware pool information
[**GetFirmwareVersionReleaseNote**](FirmwareTasksAPI.md#getfirmwareversionreleasenote) | **Get** /openapi/v1/{omadacId}/firmware/firmware/release-note | Get firmware version release note
[**GetFwUpgradeLogDetail**](FirmwareTasksAPI.md#getfwupgradelogdetail) | **Get** /openapi/v1/{omadacId}/firmware/logs/{logId} | Get grid firmware upgrade log detail
[**GetFwUpgradeLogStatus**](FirmwareTasksAPI.md#getfwupgradelogstatus) | **Get** /openapi/v1/{omadacId}/firmware/logs/{logId}/status | Get firmware upgrade status
[**GetGridFwUpgradeLogs**](FirmwareTasksAPI.md#getgridfwupgradelogs) | **Get** /openapi/v1/{omadacId}/firmware/logs | Get grid firmware upgrade logs
[**GetSettingSimpleSwitch**](FirmwareTasksAPI.md#getsettingsimpleswitch) | **Get** /openapi/v1/{omadacId}/firmware/upgrade-settings/simple | Get auto upgrade type
[**GetSimpleTaskDetail**](FirmwareTasksAPI.md#getsimpletaskdetail) | **Get** /openapi/v1/{omadacId}/firmware/simple/task | Get simple task detail
[**GetTaskList**](FirmwareTasksAPI.md#gettasklist) | **Get** /openapi/v1/{omadacId}/firmware/tasks | Get task list
[**RetryTask**](FirmwareTasksAPI.md#retrytask) | **Post** /openapi/v1/{omadacId}/firmware/task/retry | Retry task
[**RollbackTask**](FirmwareTasksAPI.md#rollbacktask) | **Post** /openapi/v1/{omadacId}/firmware/task/rollback | Rollback task
[**SaveAdvancedTask**](FirmwareTasksAPI.md#saveadvancedtask) | **Post** /openapi/v1/{omadacId}/firmware/advance/task | Save advanced task
[**UpdateAdvancedTaskStatus**](FirmwareTasksAPI.md#updateadvancedtaskstatus) | **Post** /openapi/v1/{omadacId}/firmware/advance/task/status | Update advanced task status
[**UpdateSimpleTaskDetail**](FirmwareTasksAPI.md#updatesimpletaskdetail) | **Post** /openapi/v1/{omadacId}/firmware/simple/task | Update simple task detail
[**UpgradeSettingSimpleSwitch**](FirmwareTasksAPI.md#upgradesettingsimpleswitch) | **Post** /openapi/v1/{omadacId}/firmware/upgrade-settings/simple | Modify auto upgrade type



## DeleteAdvancedTask

> OperationResponseWithoutResult DeleteAdvancedTask(ctx, omadacId).TaskId(taskId).Execute()

Delete advanced task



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.DeleteAdvancedTask(context.Background(), omadacId).TaskId(taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.DeleteAdvancedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAdvancedTask`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.DeleteAdvancedTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAdvancedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **taskId** | **string** | Task ID | 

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


## ExecuteTaskNow

> OperationResponseWithoutResult ExecuteTaskNow(ctx, omadacId).DoNowTaskOpenApiVO(doNowTaskOpenApiVO).Execute()

Execute task now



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
	doNowTaskOpenApiVO := *openapiclient.NewDoNowTaskOpenApiVO() // DoNowTaskOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.ExecuteTaskNow(context.Background(), omadacId).DoNowTaskOpenApiVO(doNowTaskOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.ExecuteTaskNow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExecuteTaskNow`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.ExecuteTaskNow`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExecuteTaskNowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **doNowTaskOpenApiVO** | [**DoNowTaskOpenApiVO**](DoNowTaskOpenApiVO.md) |  | 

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


## ExistsUpdateTaskWithLocalFirmware

> OperationResponseFwUpdateTaskLocalFirmwareExistOpenApiVO ExistsUpdateTaskWithLocalFirmware(ctx, omadacId).Execute()

Get whether there is any update task using local uploaded firmware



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.ExistsUpdateTaskWithLocalFirmware(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.ExistsUpdateTaskWithLocalFirmware``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExistsUpdateTaskWithLocalFirmware`: OperationResponseFwUpdateTaskLocalFirmwareExistOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.ExistsUpdateTaskWithLocalFirmware`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExistsUpdateTaskWithLocalFirmwareRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseFwUpdateTaskLocalFirmwareExistOpenApiVO**](OperationResponseFwUpdateTaskLocalFirmwareExistOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdvancedTaskDetail

> OperationResponseAdvanceTaskConfigResp GetAdvancedTaskDetail(ctx, omadacId).TaskId(taskId).Execute()

Get advanced task detail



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
	taskId := "taskId_example" // string | Task ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetAdvancedTaskDetail(context.Background(), omadacId).TaskId(taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetAdvancedTaskDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdvancedTaskDetail`: OperationResponseAdvanceTaskConfigResp
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetAdvancedTaskDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdvancedTaskDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **taskId** | **string** | Task ID | 

### Return type

[**OperationResponseAdvanceTaskConfigResp**](OperationResponseAdvanceTaskConfigResp.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetControllerModelAll

> OperationResponseFirmwareModelDeviceRespOpenApiVO GetControllerModelAll(ctx, omadacId).Execute()

Get all model info of managed devices in the controller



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetControllerModelAll(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetControllerModelAll``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetControllerModelAll`: OperationResponseFirmwareModelDeviceRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetControllerModelAll`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetControllerModelAllRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseFirmwareModelDeviceRespOpenApiVO**](OperationResponseFirmwareModelDeviceRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEapAdvanceTaskStats

> OperationResponseEapAdvanceTaskStatsRespOpenApiVO GetEapAdvanceTaskStats(ctx, omadacId).Execute()

Get EAP tasks statistics info in the controller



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetEapAdvanceTaskStats(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetEapAdvanceTaskStats``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEapAdvanceTaskStats`: OperationResponseEapAdvanceTaskStatsRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetEapAdvanceTaskStats`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEapAdvanceTaskStatsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseEapAdvanceTaskStatsRespOpenApiVO**](OperationResponseEapAdvanceTaskStatsRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFirmwareBadTips

> OperationResponseFirmwareBadTipsRespOpenApiVO GetFirmwareBadTips(ctx, omadacId).Execute()

Get critical/revoked firmware info in the controller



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFirmwareBadTips(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFirmwareBadTips``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwareBadTips`: OperationResponseFirmwareBadTipsRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFirmwareBadTips`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwareBadTipsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseFirmwareBadTipsRespOpenApiVO**](OperationResponseFirmwareBadTipsRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFirmwareHistoryInfo

> OperationResponseFwHistoryInfoOpenApiVO GetFirmwareHistoryInfo(ctx, omadacId).GetFwHistoryReqOpenApiVO(getFwHistoryReqOpenApiVO).Execute()

Query model firmware history information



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
	getFwHistoryReqOpenApiVO := *openapiclient.NewGetFwHistoryReqOpenApiVO() // GetFwHistoryReqOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFirmwareHistoryInfo(context.Background(), omadacId).GetFwHistoryReqOpenApiVO(getFwHistoryReqOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFirmwareHistoryInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwareHistoryInfo`: OperationResponseFwHistoryInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFirmwareHistoryInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwareHistoryInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **getFwHistoryReqOpenApiVO** | [**GetFwHistoryReqOpenApiVO**](GetFwHistoryReqOpenApiVO.md) |  | 

### Return type

[**OperationResponseFwHistoryInfoOpenApiVO**](OperationResponseFwHistoryInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFirmwareModelDevices

> OperationResponseGridVOFirmwareModelDeviceRespOpenApiVO GetFirmwareModelDevices(ctx, omadacId).Page(page).PageSize(pageSize).SortsTaskName(sortsTaskName).SortsType(sortsType).FiltersCompoundModel(filtersCompoundModel).SearchKey(searchKey).Execute()

Get device detail info of designated compound model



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsTaskName := "sortsTaskName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsType := "sortsType_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersCompoundModel := "filtersCompoundModel_example" // string | Designate the compoundModel of different firmware version the devices are using. (optional)
	searchKey := "searchKey_example" // string | Search for device name, site name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFirmwareModelDevices(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsTaskName(sortsTaskName).SortsType(sortsType).FiltersCompoundModel(filtersCompoundModel).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFirmwareModelDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwareModelDevices`: OperationResponseGridVOFirmwareModelDeviceRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFirmwareModelDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwareModelDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsTaskName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsType** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersCompoundModel** | **string** | Designate the compoundModel of different firmware version the devices are using. | 
 **searchKey** | **string** | Search for device name, site name. | 

### Return type

[**OperationResponseGridVOFirmwareModelDeviceRespOpenApiVO**](OperationResponseGridVOFirmwareModelDeviceRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFirmwarePoolList

> OperationResponseFirmwarePoolListOpenApiVO GetFirmwarePoolList(ctx, omadacId).FiltersSiteId(filtersSiteId).FiltersUpgradeable(filtersUpgradeable).FiltersDeviceType(filtersDeviceType).SearchKey(searchKey).Execute()

Get firmware pool information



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
	filtersSiteId := "filtersSiteId_example" // string | Filter query parameters, support field siteId. (optional)
	filtersUpgradeable := true // bool | Filter query parameters, support field upgradeable. (optional)
	filtersDeviceType := "filtersDeviceType_example" // string | Filter query parameters, support field deviceType. Values: gateway, switch, ap. (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field model. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFirmwarePoolList(context.Background(), omadacId).FiltersSiteId(filtersSiteId).FiltersUpgradeable(filtersUpgradeable).FiltersDeviceType(filtersDeviceType).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFirmwarePoolList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwarePoolList`: OperationResponseFirmwarePoolListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFirmwarePoolList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwarePoolListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filtersSiteId** | **string** | Filter query parameters, support field siteId. | 
 **filtersUpgradeable** | **bool** | Filter query parameters, support field upgradeable. | 
 **filtersDeviceType** | **string** | Filter query parameters, support field deviceType. Values: gateway, switch, ap. | 
 **searchKey** | **string** | Fuzzy query parameters, support field model. | 

### Return type

[**OperationResponseFirmwarePoolListOpenApiVO**](OperationResponseFirmwarePoolListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFirmwareVersionReleaseNote

> OperationResponseFirmwareReleaseNoteRespOpenApiVO GetFirmwareVersionReleaseNote(ctx, omadacId).SeriesId(seriesId).Version(version).Execute()

Get firmware version release note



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
	seriesId := "seriesId_example" // string | Designate firmware of a series of models, comprised of 2 parts: hwId and oemId(without any separator)
	version := "version_example" // string | Designate the firmware version, like 'x.y.z' format.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFirmwareVersionReleaseNote(context.Background(), omadacId).SeriesId(seriesId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFirmwareVersionReleaseNote``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFirmwareVersionReleaseNote`: OperationResponseFirmwareReleaseNoteRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFirmwareVersionReleaseNote`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFirmwareVersionReleaseNoteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **seriesId** | **string** | Designate firmware of a series of models, comprised of 2 parts: hwId and oemId(without any separator) | 
 **version** | **string** | Designate the firmware version, like &#39;x.y.z&#39; format. | 

### Return type

[**OperationResponseFirmwareReleaseNoteRespOpenApiVO**](OperationResponseFirmwareReleaseNoteRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFwUpgradeLogDetail

> OperationResponseFwUpgradeLogDetailOpenApiVO GetFwUpgradeLogDetail(ctx, omadacId, logId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersUpgradeStatus(filtersUpgradeStatus).SortsModel(sortsModel).SortsDeviceName(sortsDeviceName).Execute()

Get grid firmware upgrade log detail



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
	logId := "logId_example" // string | logId
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field  (optional)
	filtersUpgradeStatus := int32(56) // int32 | Filter query parameters, support field  (optional)
	sortsModel := "sortsModel_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsDeviceName := "sortsDeviceName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFwUpgradeLogDetail(context.Background(), omadacId, logId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersUpgradeStatus(filtersUpgradeStatus).SortsModel(sortsModel).SortsDeviceName(sortsDeviceName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFwUpgradeLogDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFwUpgradeLogDetail`: OperationResponseFwUpgradeLogDetailOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFwUpgradeLogDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**logId** | **string** | logId | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFwUpgradeLogDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field  | 
 **filtersUpgradeStatus** | **int32** | Filter query parameters, support field  | 
 **sortsModel** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsDeviceName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 

### Return type

[**OperationResponseFwUpgradeLogDetailOpenApiVO**](OperationResponseFwUpgradeLogDetailOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFwUpgradeLogStatus

> OperationResponseFwUpgradeStatusOpenApiVO GetFwUpgradeLogStatus(ctx, omadacId, logId).Execute()

Get firmware upgrade status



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
	logId := "logId_example" // string | logId

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetFwUpgradeLogStatus(context.Background(), omadacId, logId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetFwUpgradeLogStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFwUpgradeLogStatus`: OperationResponseFwUpgradeStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetFwUpgradeLogStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**logId** | **string** | logId | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFwUpgradeLogStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseFwUpgradeStatusOpenApiVO**](OperationResponseFwUpgradeStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridFwUpgradeLogs

> OperationResponseFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO GetGridFwUpgradeLogs(ctx, omadacId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersScheduleType(filtersScheduleType).FiltersResultType(filtersResultType).SortsExeTime(sortsExeTime).SortsScheduleType(sortsScheduleType).Execute()

Get grid firmware upgrade logs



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field taskName. (optional)
	filtersScheduleType := int32(56) // int32 | Filter query parameters, support field scheduleType. 0: scheduled (single); 1: repeat. (optional)
	filtersResultType := "filtersResultType_example" // string | Filter query parameters, support field resultType. 0: successful; 1: failed. (optional)
	sortsExeTime := "sortsExeTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsScheduleType := "sortsScheduleType_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetGridFwUpgradeLogs(context.Background(), omadacId).Page(page).PageSize(pageSize).SearchKey(searchKey).FiltersScheduleType(filtersScheduleType).FiltersResultType(filtersResultType).SortsExeTime(sortsExeTime).SortsScheduleType(sortsScheduleType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetGridFwUpgradeLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridFwUpgradeLogs`: OperationResponseFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetGridFwUpgradeLogs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridFwUpgradeLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field taskName. | 
 **filtersScheduleType** | **int32** | Filter query parameters, support field scheduleType. 0: scheduled (single); 1: repeat. | 
 **filtersResultType** | **string** | Filter query parameters, support field resultType. 0: successful; 1: failed. | 
 **sortsExeTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsScheduleType** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 

### Return type

[**OperationResponseFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO**](OperationResponseFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSettingSimpleSwitch

> OperationResponseUpgradeSettingSimpleSwitchOpenApiVO GetSettingSimpleSwitch(ctx, omadacId).Execute()

Get auto upgrade type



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetSettingSimpleSwitch(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetSettingSimpleSwitch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSettingSimpleSwitch`: OperationResponseUpgradeSettingSimpleSwitchOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetSettingSimpleSwitch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSettingSimpleSwitchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseUpgradeSettingSimpleSwitchOpenApiVO**](OperationResponseUpgradeSettingSimpleSwitchOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSimpleTaskDetail

> OperationResponseSimpleTaskConfig GetSimpleTaskDetail(ctx, omadacId).Execute()

Get simple task detail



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetSimpleTaskDetail(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetSimpleTaskDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSimpleTaskDetail`: OperationResponseSimpleTaskConfig
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetSimpleTaskDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSimpleTaskDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseSimpleTaskConfig**](OperationResponseSimpleTaskConfig.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTaskList

> OperationResponseFwUpgradeTasksRespGridOpenApiVO GetTaskList(ctx, omadacId).Page(page).PageSize(pageSize).SortsTaskName(sortsTaskName).SortsType(sortsType).FiltersScheduleType(filtersScheduleType).Execute()

Get task list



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsTaskName := "sortsTaskName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsType := "sortsType_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersScheduleType := "filtersScheduleType_example" // string | Filter query parameters, support field scheduleType. 0: scheduled (single); 1: repeat. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.GetTaskList(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsTaskName(sortsTaskName).SortsType(sortsType).FiltersScheduleType(filtersScheduleType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.GetTaskList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTaskList`: OperationResponseFwUpgradeTasksRespGridOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.GetTaskList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTaskListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsTaskName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsType** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersScheduleType** | **string** | Filter query parameters, support field scheduleType. 0: scheduled (single); 1: repeat. | 

### Return type

[**OperationResponseFwUpgradeTasksRespGridOpenApiVO**](OperationResponseFwUpgradeTasksRespGridOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RetryTask

> OperationResponseWithoutResult RetryTask(ctx, omadacId).SpecialFwUpgradeTask(specialFwUpgradeTask).Execute()

Retry task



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
	specialFwUpgradeTask := *openapiclient.NewSpecialFwUpgradeTask() // SpecialFwUpgradeTask | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.RetryTask(context.Background(), omadacId).SpecialFwUpgradeTask(specialFwUpgradeTask).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.RetryTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RetryTask`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.RetryTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRetryTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **specialFwUpgradeTask** | [**SpecialFwUpgradeTask**](SpecialFwUpgradeTask.md) |  | 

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


## RollbackTask

> OperationResponseWithoutResult RollbackTask(ctx, omadacId).SpecialFwUpgradeTask(specialFwUpgradeTask).Execute()

Rollback task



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
	specialFwUpgradeTask := *openapiclient.NewSpecialFwUpgradeTask() // SpecialFwUpgradeTask | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.RollbackTask(context.Background(), omadacId).SpecialFwUpgradeTask(specialFwUpgradeTask).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.RollbackTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RollbackTask`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.RollbackTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRollbackTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **specialFwUpgradeTask** | [**SpecialFwUpgradeTask**](SpecialFwUpgradeTask.md) |  | 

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


## SaveAdvancedTask

> OperationResponseSaveAdvanceTaskRespVO SaveAdvancedTask(ctx, omadacId).AdvanceTaskConfig(advanceTaskConfig).Execute()

Save advanced task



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
	advanceTaskConfig := *openapiclient.NewAdvanceTaskConfig(int32(123)) // AdvanceTaskConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.SaveAdvancedTask(context.Background(), omadacId).AdvanceTaskConfig(advanceTaskConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.SaveAdvancedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SaveAdvancedTask`: OperationResponseSaveAdvanceTaskRespVO
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.SaveAdvancedTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSaveAdvancedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **advanceTaskConfig** | [**AdvanceTaskConfig**](AdvanceTaskConfig.md) |  | 

### Return type

[**OperationResponseSaveAdvanceTaskRespVO**](OperationResponseSaveAdvanceTaskRespVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAdvancedTaskStatus

> OperationResponseWithoutResult UpdateAdvancedTaskStatus(ctx, omadacId).TaskStatus(taskStatus).Execute()

Update advanced task status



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
	taskStatus := *openapiclient.NewTaskStatus() // TaskStatus | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.UpdateAdvancedTaskStatus(context.Background(), omadacId).TaskStatus(taskStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.UpdateAdvancedTaskStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAdvancedTaskStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.UpdateAdvancedTaskStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAdvancedTaskStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **taskStatus** | [**TaskStatus**](TaskStatus.md) |  | 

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


## UpdateSimpleTaskDetail

> OperationResponseSaveSimpleTaskResp UpdateSimpleTaskDetail(ctx, omadacId).SimpleTaskConfig(simpleTaskConfig).Execute()

Update simple task detail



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
	simpleTaskConfig := *openapiclient.NewSimpleTaskConfig() // SimpleTaskConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.UpdateSimpleTaskDetail(context.Background(), omadacId).SimpleTaskConfig(simpleTaskConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.UpdateSimpleTaskDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSimpleTaskDetail`: OperationResponseSaveSimpleTaskResp
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.UpdateSimpleTaskDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSimpleTaskDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **simpleTaskConfig** | [**SimpleTaskConfig**](SimpleTaskConfig.md) |  | 

### Return type

[**OperationResponseSaveSimpleTaskResp**](OperationResponseSaveSimpleTaskResp.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpgradeSettingSimpleSwitch

> OperationResponseVoid UpgradeSettingSimpleSwitch(ctx, omadacId).UpgradeSettingSimpleSwitchOpenApiVO(upgradeSettingSimpleSwitchOpenApiVO).Execute()

Modify auto upgrade type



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
	upgradeSettingSimpleSwitchOpenApiVO := *openapiclient.NewUpgradeSettingSimpleSwitchOpenApiVO(int32(123)) // UpgradeSettingSimpleSwitchOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FirmwareTasksAPI.UpgradeSettingSimpleSwitch(context.Background(), omadacId).UpgradeSettingSimpleSwitchOpenApiVO(upgradeSettingSimpleSwitchOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FirmwareTasksAPI.UpgradeSettingSimpleSwitch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpgradeSettingSimpleSwitch`: OperationResponseVoid
	fmt.Fprintf(os.Stdout, "Response from `FirmwareTasksAPI.UpgradeSettingSimpleSwitch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpgradeSettingSimpleSwitchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **upgradeSettingSimpleSwitchOpenApiVO** | [**UpgradeSettingSimpleSwitchOpenApiVO**](UpgradeSettingSimpleSwitchOpenApiVO.md) |  | 

### Return type

[**OperationResponseVoid**](OperationResponseVoid.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

