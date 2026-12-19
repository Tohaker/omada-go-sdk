# IncidentsAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddAnomalySettingIgnoredMacs**](IncidentsAPI.md#addanomalysettingignoredmacs) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/ignored-macs | Add MACs to anomaly setting ignore list
[**BatchDeleteAggregateIncident**](IncidentsAPI.md#batchdeleteaggregateincident) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incidents/batch-delete | Batch delete existing aggregate incidents
[**BatchDeleteIncidents**](IncidentsAPI.md#batchdeleteincidents) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incident/batch-delete | Batch delete existing incidents
[**DeleteAggregateIncident**](IncidentsAPI.md#deleteaggregateincident) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incidents | Delete aggregate incident
[**DeleteAnomalySettingIgnoredMacs**](IncidentsAPI.md#deleteanomalysettingignoredmacs) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/ignored-macs/batch-delete | Batch delete MACs from anomaly setting ignore list
[**DeleteIncidents**](IncidentsAPI.md#deleteincidents) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incident | Delete incidents
[**GetAnomalyEventSettingForSite**](IncidentsAPI.md#getanomalyeventsettingforsite) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting | Get site incident event setting
[**GetAnomalySettingIgnorableClients**](IncidentsAPI.md#getanomalysettingignorableclients) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/{anomalyCode}/ignored/available-clients | Get clients eligible for the anomaly setting ignore list
[**GetAnomalySettingIgnorableDevices**](IncidentsAPI.md#getanomalysettingignorabledevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/{anomalyCode}/ignored/available-devices | Get adopted devices eligible for the anomaly setting ignore list
[**GetAnomalySettingIgnoredClientsList**](IncidentsAPI.md#getanomalysettingignoredclientslist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/{anomalyCode}/ignored-clients | Get anomaly setting ignore clients
[**GetAnomalySettingIgnoredDevicesList**](IncidentsAPI.md#getanomalysettingignoreddeviceslist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/{anomalyCode}/ignored-devices | Get anomaly setting ignore devices
[**GetCategoryEventCount**](IncidentsAPI.md#getcategoryeventcount) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/category | Get incident category event count
[**GetGridStackIncidentListV2**](IncidentsAPI.md#getgridstackincidentlistv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/incident/stack/{stackId} | Get grid stack incident list V2
[**GetIncidentDetail**](IncidentsAPI.md#getincidentdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incident/{incidentId} | Get incident detail
[**GetIncidentDistribution**](IncidentsAPI.md#getincidentdistribution) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/overview/incident-distribution | Get incident overview distribution
[**GetIncidentsListV2ByVersionHeader**](IncidentsAPI.md#getincidentslistv2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incidents | Get grid incident list V2
[**GetIncidentsRanking**](IncidentsAPI.md#getincidentsranking) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incidents/ranking-cards | Query incidents ranking cards
[**GetInfluencingClients**](IncidentsAPI.md#getinfluencingclients) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/{mac}/influencing-clients | Get Influencing clients by an incident
[**GetInfluencingDevices**](IncidentsAPI.md#getinfluencingdevices) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/{mac}/influencing-devices | Get Influencing devices by an incident
[**GetNotificationTemplate1**](IncidentsAPI.md#getnotificationtemplate1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/notification | Get incident notification info
[**GetObjectGridIncidentV2ByVersionHeader**](IncidentsAPI.md#getobjectgridincidentv2byversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/incident/{mac} | Get grid device incident list V2
[**GetObjectHealthIncidentV2**](IncidentsAPI.md#getobjecthealthincidentv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/health/incident/{mac} | Get device/client health incidents V2
[**GetOverviewStatistics**](IncidentsAPI.md#getoverviewstatistics) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/overview/statistics | Get incident overview statistics
[**GetRankingCards**](IncidentsAPI.md#getrankingcards) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/overview/ranking-cards | Query incident overview ranking cards
[**GetUnresolvedIncidentCount**](IncidentsAPI.md#getunresolvedincidentcount) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/unresolved-incidents | Get unresolved incident count
[**ModifyAggregateIncidentStatus**](IncidentsAPI.md#modifyaggregateincidentstatus) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incidents/status | Modify aggregate incident status
[**ModifyAnomalyEventSettingForSite**](IncidentsAPI.md#modifyanomalyeventsettingforsite) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting/modify | Modify site incident event setting
[**ModifyIncidentStatus**](IncidentsAPI.md#modifyincidentstatus) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/incident/status | Modify incident status
[**ModifyNotification**](IncidentsAPI.md#modifynotification) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/notification | Set incident notification info
[**ModifySetting**](IncidentsAPI.md#modifysetting) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/anomaly/setting | Modify site incident event setting



## AddAnomalySettingIgnoredMacs

> OperationResponseObject AddAnomalySettingIgnoredMacs(ctx, omadacId, siteId).IgnoredMacsEditOpenApiVO(ignoredMacsEditOpenApiVO).Execute()

Add MACs to anomaly setting ignore list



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
	ignoredMacsEditOpenApiVO := *openapiclient.NewIgnoredMacsEditOpenApiVO("01003014") // IgnoredMacsEditOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.AddAnomalySettingIgnoredMacs(context.Background(), omadacId, siteId).IgnoredMacsEditOpenApiVO(ignoredMacsEditOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.AddAnomalySettingIgnoredMacs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddAnomalySettingIgnoredMacs`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.AddAnomalySettingIgnoredMacs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddAnomalySettingIgnoredMacsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ignoredMacsEditOpenApiVO** | [**IgnoredMacsEditOpenApiVO**](IgnoredMacsEditOpenApiVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchDeleteAggregateIncident

> OperationResponseWithoutResult BatchDeleteAggregateIncident(ctx, omadacId, siteId).AnomalyTimerSettingVO(anomalyTimerSettingVO).Execute()

Batch delete existing aggregate incidents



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
	anomalyTimerSettingVO := *openapiclient.NewAnomalyTimerSettingVO(int64(123), int64(123), int32(123)) // AnomalyTimerSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.BatchDeleteAggregateIncident(context.Background(), omadacId, siteId).AnomalyTimerSettingVO(anomalyTimerSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.BatchDeleteAggregateIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteAggregateIncident`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.BatchDeleteAggregateIncident`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteAggregateIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyTimerSettingVO** | [**AnomalyTimerSettingVO**](AnomalyTimerSettingVO.md) |  | 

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


## BatchDeleteIncidents

> OperationResponseObject BatchDeleteIncidents(ctx, omadacId, siteId).DeleteAnomalyListSettingVO(deleteAnomalyListSettingVO).Execute()

Batch delete existing incidents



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
	deleteAnomalyListSettingVO := *openapiclient.NewDeleteAnomalyListSettingVO() // DeleteAnomalyListSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.BatchDeleteIncidents(context.Background(), omadacId, siteId).DeleteAnomalyListSettingVO(deleteAnomalyListSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.BatchDeleteIncidents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchDeleteIncidents`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.BatchDeleteIncidents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchDeleteIncidentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteAnomalyListSettingVO** | [**DeleteAnomalyListSettingVO**](DeleteAnomalyListSettingVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAggregateIncident

> OperationResponseObject DeleteAggregateIncident(ctx, omadacId, siteId).AnomalyTimerSettingVO(anomalyTimerSettingVO).Execute()

Delete aggregate incident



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
	anomalyTimerSettingVO := *openapiclient.NewAnomalyTimerSettingVO(int64(123), int64(123), int32(123)) // AnomalyTimerSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.DeleteAggregateIncident(context.Background(), omadacId, siteId).AnomalyTimerSettingVO(anomalyTimerSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteAggregateIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAggregateIncident`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.DeleteAggregateIncident`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAggregateIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyTimerSettingVO** | [**AnomalyTimerSettingVO**](AnomalyTimerSettingVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAnomalySettingIgnoredMacs

> OperationResponseObject DeleteAnomalySettingIgnoredMacs(ctx, omadacId, siteId).IgnoredMacsEditOpenApiVO(ignoredMacsEditOpenApiVO).Execute()

Batch delete MACs from anomaly setting ignore list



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
	ignoredMacsEditOpenApiVO := *openapiclient.NewIgnoredMacsEditOpenApiVO("01003014") // IgnoredMacsEditOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.DeleteAnomalySettingIgnoredMacs(context.Background(), omadacId, siteId).IgnoredMacsEditOpenApiVO(ignoredMacsEditOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteAnomalySettingIgnoredMacs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAnomalySettingIgnoredMacs`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.DeleteAnomalySettingIgnoredMacs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAnomalySettingIgnoredMacsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **ignoredMacsEditOpenApiVO** | [**IgnoredMacsEditOpenApiVO**](IgnoredMacsEditOpenApiVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteIncidents

> OperationResponseObject DeleteIncidents(ctx, omadacId, siteId).DeleteAnomalyListSettingVO(deleteAnomalyListSettingVO).Execute()

Delete incidents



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
	deleteAnomalyListSettingVO := *openapiclient.NewDeleteAnomalyListSettingVO() // DeleteAnomalyListSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.DeleteIncidents(context.Background(), omadacId, siteId).DeleteAnomalyListSettingVO(deleteAnomalyListSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteIncidents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteIncidents`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.DeleteIncidents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIncidentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deleteAnomalyListSettingVO** | [**DeleteAnomalyListSettingVO**](DeleteAnomalyListSettingVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAnomalyEventSettingForSite

> OperationResponseAnomalySettingGridVOAnomalyEventSettingOpenApiVO GetAnomalyEventSettingForSite(ctx, omadacId, siteId).Page(page).PageSize(pageSize).FiltersEnable(filtersEnable).FiltersLevel(filtersLevel).FiltersCategory(filtersCategory).Execute()

Get site incident event setting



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
	filtersEnable := int32(56) // int32 | Filter query parameters, support field enable, it should be a value as follows: 0:enable, 1:disable, example:0. (optional)
	filtersLevel := int32(56) // int32 | Filter query parameters, support field level, it should be a value as follows: 0:Critical, 1:Error, 2:Warning, 3: Info, example:1. (optional)
	filtersCategory := "filtersCategory_example" // string | Filter query parameters, support field category, one or more categories, each category should be a value as follows: 11:Access, 12:Authentication, 13:Roaming, 14:Wireless Network, 15:Wired Network, 16:Link, 17:WAN and Services, 18:Device Status, 19:Security, example: 11 Or 12,13,14 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetAnomalyEventSettingForSite(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).FiltersEnable(filtersEnable).FiltersLevel(filtersLevel).FiltersCategory(filtersCategory).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetAnomalyEventSettingForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAnomalyEventSettingForSite`: OperationResponseAnomalySettingGridVOAnomalyEventSettingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetAnomalyEventSettingForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAnomalyEventSettingForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersEnable** | **int32** | Filter query parameters, support field enable, it should be a value as follows: 0:enable, 1:disable, example:0. | 
 **filtersLevel** | **int32** | Filter query parameters, support field level, it should be a value as follows: 0:Critical, 1:Error, 2:Warning, 3: Info, example:1. | 
 **filtersCategory** | **string** | Filter query parameters, support field category, one or more categories, each category should be a value as follows: 11:Access, 12:Authentication, 13:Roaming, 14:Wireless Network, 15:Wired Network, 16:Link, 17:WAN and Services, 18:Device Status, 19:Security, example: 11 Or 12,13,14 | 

### Return type

[**OperationResponseAnomalySettingGridVOAnomalyEventSettingOpenApiVO**](OperationResponseAnomalySettingGridVOAnomalyEventSettingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAnomalySettingIgnorableClients

> OperationResponseGridVOAvailableClientVO GetAnomalySettingIgnorableClients(ctx, omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get clients eligible for the anomaly setting ignore list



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
	anomalyCode := "anomalyCode_example" // string | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field mac,name,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetAnomalySettingIgnorableClients(context.Background(), omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetAnomalySettingIgnorableClients``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAnomalySettingIgnorableClients`: OperationResponseGridVOAvailableClientVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetAnomalySettingIgnorableClients`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**anomalyCode** | **string** | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAnomalySettingIgnorableClientsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field mac,name,ip. | 

### Return type

[**OperationResponseGridVOAvailableClientVO**](OperationResponseGridVOAvailableClientVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAnomalySettingIgnorableDevices

> OperationResponseGridVOAvailableDeviceVO GetAnomalySettingIgnorableDevices(ctx, omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get adopted devices eligible for the anomaly setting ignore list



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
	anomalyCode := "anomalyCode_example" // string | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field mac,name,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetAnomalySettingIgnorableDevices(context.Background(), omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetAnomalySettingIgnorableDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAnomalySettingIgnorableDevices`: OperationResponseGridVOAvailableDeviceVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetAnomalySettingIgnorableDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**anomalyCode** | **string** | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAnomalySettingIgnorableDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field mac,name,ip. | 

### Return type

[**OperationResponseGridVOAvailableDeviceVO**](OperationResponseGridVOAvailableDeviceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAnomalySettingIgnoredClientsList

> OperationResponseGridVOIgnoredClientDetailVO GetAnomalySettingIgnoredClientsList(ctx, omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get anomaly setting ignore clients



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
	anomalyCode := "anomalyCode_example" // string | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field mac,type,name,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetAnomalySettingIgnoredClientsList(context.Background(), omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetAnomalySettingIgnoredClientsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAnomalySettingIgnoredClientsList`: OperationResponseGridVOIgnoredClientDetailVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetAnomalySettingIgnoredClientsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**anomalyCode** | **string** | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAnomalySettingIgnoredClientsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field mac,type,name,ip. | 

### Return type

[**OperationResponseGridVOIgnoredClientDetailVO**](OperationResponseGridVOIgnoredClientDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAnomalySettingIgnoredDevicesList

> OperationResponseGridVOIgnoredDeviceDetailVO GetAnomalySettingIgnoredDevicesList(ctx, omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()

Get anomaly setting ignore devices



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
	anomalyCode := "anomalyCode_example" // string | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field mac,type,name,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetAnomalySettingIgnoredDevicesList(context.Background(), omadacId, siteId, anomalyCode).Page(page).PageSize(pageSize).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetAnomalySettingIgnoredDevicesList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAnomalySettingIgnoredDevicesList`: OperationResponseGridVOIgnoredDeviceDetailVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetAnomalySettingIgnoredDevicesList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**anomalyCode** | **string** | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAnomalySettingIgnoredDevicesListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **searchKey** | **string** | Fuzzy query parameters, support field mac,type,name,ip. | 

### Return type

[**OperationResponseGridVOIgnoredDeviceDetailVO**](OperationResponseGridVOIgnoredDeviceDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCategoryEventCount

> OperationResponseListAnomalyCategoryEventCountVO GetCategoryEventCount(ctx, omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Category(category).Execute()

Get incident category event count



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
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds
	category := int32(56) // int32 | Incident category (11-19)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetCategoryEventCount(context.Background(), omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Category(category).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetCategoryEventCount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCategoryEventCount`: OperationResponseListAnomalyCategoryEventCountVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetCategoryEventCount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCategoryEventCountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 
 **category** | **int32** | Incident category (11-19) | 

### Return type

[**OperationResponseListAnomalyCategoryEventCountVO**](OperationResponseListAnomalyCategoryEventCountVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackIncidentListV2

> OperationResponseAnomalyGridV2VOAnomalyAggregateVO GetGridStackIncidentListV2(ctx, omadacId, siteId, stackId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).Execute()

Get grid stack incident list V2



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
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	filtersStatus := int32(56) // int32 | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetGridStackIncidentListV2(context.Background(), omadacId, siteId, stackId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetGridStackIncidentListV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackIncidentListV2`: OperationResponseAnomalyGridV2VOAnomalyAggregateVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetGridStackIncidentListV2`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackIncidentListV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **filtersStatus** | **int32** | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseAnomalyGridV2VOAnomalyAggregateVO**](OperationResponseAnomalyGridV2VOAnomalyAggregateVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentDetail

> OperationResponseAnomalyVO GetIncidentDetail(ctx, omadacId, siteId, incidentId).Execute()

Get incident detail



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
	incidentId := "incidentId_example" // string | Incident ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentDetail(context.Background(), omadacId, siteId, incidentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentDetail`: OperationResponseAnomalyVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentDetail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**incidentId** | **string** | Incident ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseAnomalyVO**](OperationResponseAnomalyVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentDistribution

> OperationResponseIncidentDistributionOpenApiVO GetIncidentDistribution(ctx, omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Execute()

Get incident overview distribution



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
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentDistribution(context.Background(), omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentDistribution``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentDistribution`: OperationResponseIncidentDistributionOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentDistribution`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentDistributionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 

### Return type

[**OperationResponseIncidentDistributionOpenApiVO**](OperationResponseIncidentDistributionOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentsListV2ByVersionHeader

> OperationResponseAnomalyGridVOAnomalyAggregateVO GetIncidentsListV2ByVersionHeader(ctx, omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).FiltersCategory(filtersCategory).FiltersAnomalyCode(filtersAnomalyCode).FiltersIncidentType(filtersIncidentType).SortsResolvedTime(sortsResolvedTime).Execute()

Get grid incident list V2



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
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	filtersStatus := int32(56) // int32 | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	filtersCategory := "filtersCategory_example" // string | Anomaly category filter (optional)
	filtersAnomalyCode := "filtersAnomalyCode_example" // string | Anomaly code filter (optional)
	filtersIncidentType := int32(56) // int32 | Incident type filter: 0=one-time event, 1=continuous event (optional)
	sortsResolvedTime := "sortsResolvedTime_example" // string | Sort by resolved timestamp. Values: asc/desc. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentsListV2ByVersionHeader(context.Background(), omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).FiltersCategory(filtersCategory).FiltersAnomalyCode(filtersAnomalyCode).FiltersIncidentType(filtersIncidentType).SortsResolvedTime(sortsResolvedTime).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentsListV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentsListV2ByVersionHeader`: OperationResponseAnomalyGridVOAnomalyAggregateVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentsListV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentsListV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **filtersStatus** | **int32** | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **filtersCategory** | **string** | Anomaly category filter | 
 **filtersAnomalyCode** | **string** | Anomaly code filter | 
 **filtersIncidentType** | **int32** | Incident type filter: 0&#x3D;one-time event, 1&#x3D;continuous event | 
 **sortsResolvedTime** | **string** | Sort by resolved timestamp. Values: asc/desc. | 

### Return type

[**OperationResponseAnomalyGridVOAnomalyAggregateVO**](OperationResponseAnomalyGridVOAnomalyAggregateVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentsRanking

> OperationResponseIncidentRankingResultVO GetIncidentsRanking(ctx, omadacId, siteId).IncidentRankingQueryVO(incidentRankingQueryVO).Execute()

Query incidents ranking cards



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
	incidentRankingQueryVO := *openapiclient.NewIncidentRankingQueryVO(int32(1001001), int64(123), int64(123)) // IncidentRankingQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentsRanking(context.Background(), omadacId, siteId).IncidentRankingQueryVO(incidentRankingQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentsRanking``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentsRanking`: OperationResponseIncidentRankingResultVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentsRanking`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentsRankingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **incidentRankingQueryVO** | [**IncidentRankingQueryVO**](IncidentRankingQueryVO.md) |  | 

### Return type

[**OperationResponseIncidentRankingResultVO**](OperationResponseIncidentRankingResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInfluencingClients

> OperationResponseGridVOInfluencingClientVO GetInfluencingClients(ctx, omadacId, siteId, mac).AnomalyCode(anomalyCode).StartTime(startTime).EndTime(endTime).Status(status).Page(page).PageSize(pageSize).SortsName(sortsName).FiltersActive(filtersActive).SearchKey(searchKey).Execute()

Get Influencing clients by an incident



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
	mac := "mac_example" // string | Client MAC address, like AA-BB-CC-DD-EE-FF
	anomalyCode := "anomalyCode_example" // string | Anomaly Code
	startTime := int64(789) // int64 | Start time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. (optional)
	endTime := int64(789) // int64 | End time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. (optional)
	status := int32(56) // int32 | Status of the incident. 0: unresolved, 1: resolved, 2: ignored, 3: ongoing, null: all (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsName := "sortsName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersActive := "filtersActive_example" // string | Filter query parameters, support field active: true/false. (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field clientName,mac,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetInfluencingClients(context.Background(), omadacId, siteId, mac).AnomalyCode(anomalyCode).StartTime(startTime).EndTime(endTime).Status(status).Page(page).PageSize(pageSize).SortsName(sortsName).FiltersActive(filtersActive).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetInfluencingClients``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInfluencingClients`: OperationResponseGridVOInfluencingClientVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetInfluencingClients`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**mac** | **string** | Client MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetInfluencingClientsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **anomalyCode** | **string** | Anomaly Code | 
 **startTime** | **int64** | Start time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. | 
 **endTime** | **int64** | End time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. | 
 **status** | **int32** | Status of the incident. 0: unresolved, 1: resolved, 2: ignored, 3: ongoing, null: all | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersActive** | **string** | Filter query parameters, support field active: true/false. | 
 **searchKey** | **string** | Fuzzy query parameters, support field clientName,mac,ip. | 

### Return type

[**OperationResponseGridVOInfluencingClientVO**](OperationResponseGridVOInfluencingClientVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInfluencingDevices

> OperationResponseGridVOInfluencingDeviceVO GetInfluencingDevices(ctx, omadacId, siteId, mac).AnomalyCode(anomalyCode).StartTime(startTime).EndTime(endTime).Status(status).Page(page).PageSize(pageSize).SortsName(sortsName).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()

Get Influencing devices by an incident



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
	mac := "mac_example" // string | Device MAC address, like AA-BB-CC-DD-EE-FF
	anomalyCode := "anomalyCode_example" // string | Anomaly Code
	startTime := int64(789) // int64 | Start time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. (optional)
	endTime := int64(789) // int64 | End time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. (optional)
	status := int32(56) // int32 | Status of the incident. 0: unresolved, 1: resolved, 2: ignored, 3: ongoing, null: all (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsName := "sortsName_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field status (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field deviceName,mac,ip. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetInfluencingDevices(context.Background(), omadacId, siteId, mac).AnomalyCode(anomalyCode).StartTime(startTime).EndTime(endTime).Status(status).Page(page).PageSize(pageSize).SortsName(sortsName).FiltersStatus(filtersStatus).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetInfluencingDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInfluencingDevices`: OperationResponseGridVOInfluencingDeviceVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetInfluencingDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**mac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetInfluencingDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **anomalyCode** | **string** | Anomaly Code | 
 **startTime** | **int64** | Start time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. | 
 **endTime** | **int64** | End time of the query range, in milliseconds. If both startTime and endTime are omitted, the server defaults to the last 30 days. | 
 **status** | **int32** | Status of the incident. 0: unresolved, 1: resolved, 2: ignored, 3: ongoing, null: all | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsName** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersStatus** | **string** | Filter query parameters, support field status | 
 **searchKey** | **string** | Fuzzy query parameters, support field deviceName,mac,ip. | 

### Return type

[**OperationResponseGridVOInfluencingDeviceVO**](OperationResponseGridVOInfluencingDeviceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNotificationTemplate1

> OperationResponseNotificationOpenApiVO GetNotificationTemplate1(ctx, omadacId, siteId).Execute()

Get incident notification info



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
	resp, r, err := apiClient.IncidentsAPI.GetNotificationTemplate1(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetNotificationTemplate1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNotificationTemplate1`: OperationResponseNotificationOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetNotificationTemplate1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNotificationTemplate1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseNotificationOpenApiVO**](OperationResponseNotificationOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetObjectGridIncidentV2ByVersionHeader

> OperationResponseAnomalyGridV2VOAnomalyAggregateVO GetObjectGridIncidentV2ByVersionHeader(ctx, omadacId, siteId, mac).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).SortsResolvedTime(sortsResolvedTime).Execute()

Get grid device incident list V2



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
	mac := "mac_example" // string | Device or client MAC address
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	filtersStatus := int32(56) // int32 | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsResolvedTime := "sortsResolvedTime_example" // string | Sort by resolved timestamp. Values: asc/desc. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetObjectGridIncidentV2ByVersionHeader(context.Background(), omadacId, siteId, mac).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).FiltersStatus(filtersStatus).Page(page).PageSize(pageSize).SortsResolvedTime(sortsResolvedTime).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetObjectGridIncidentV2ByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetObjectGridIncidentV2ByVersionHeader`: OperationResponseAnomalyGridV2VOAnomalyAggregateVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetObjectGridIncidentV2ByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**mac** | **string** | Device or client MAC address | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetObjectGridIncidentV2ByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **filtersStatus** | **int32** | Incident status filter. 0: Unresolved, 1: Resolved, 2: Ignored (deprecated from v6.4), 3: Ongoing (deprecated from v6.4), null: All. As of v6.4, 2 and 3 are legacy values and are collapsed into 0 by v6.4+ endpoints; only pre-v6.4 endpoints recognize the original legacy values. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsResolvedTime** | **string** | Sort by resolved timestamp. Values: asc/desc. | 

### Return type

[**OperationResponseAnomalyGridV2VOAnomalyAggregateVO**](OperationResponseAnomalyGridV2VOAnomalyAggregateVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetObjectHealthIncidentV2

> OperationResponseListAnomalyBriefCountVO GetObjectHealthIncidentV2(ctx, omadacId, siteId, mac).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).Execute()

Get device/client health incidents V2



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
	mac := "mac_example" // string | Device or client MAC address
	filtersStartTime := int64(789) // int64 | Start time in milliseconds
	filtersEndTime := int64(789) // int64 | End time in milliseconds
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetObjectHealthIncidentV2(context.Background(), omadacId, siteId, mac).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetObjectHealthIncidentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetObjectHealthIncidentV2`: OperationResponseListAnomalyBriefCountVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetObjectHealthIncidentV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**mac** | **string** | Device or client MAC address | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetObjectHealthIncidentV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListAnomalyBriefCountVO**](OperationResponseListAnomalyBriefCountVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOverviewStatistics

> OperationResponseOverviewStatisticsOpenApiVO GetOverviewStatistics(ctx, omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Execute()

Get incident overview statistics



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
	filtersStartTime := int64(1646356605000) // int64 | Start time in milliseconds
	filtersEndTime := int64(1646360205000) // int64 | End time in milliseconds

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetOverviewStatistics(context.Background(), omadacId, siteId).FiltersStartTime(filtersStartTime).FiltersEndTime(filtersEndTime).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetOverviewStatistics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOverviewStatistics`: OperationResponseOverviewStatisticsOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetOverviewStatistics`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOverviewStatisticsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersStartTime** | **int64** | Start time in milliseconds | 
 **filtersEndTime** | **int64** | End time in milliseconds | 

### Return type

[**OperationResponseOverviewStatisticsOpenApiVO**](OperationResponseOverviewStatisticsOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRankingCards

> OperationResponseIncidentRankingResultVO GetRankingCards(ctx, omadacId, siteId).IncidentRankingQueryVO(incidentRankingQueryVO).Execute()

Query incident overview ranking cards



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
	incidentRankingQueryVO := *openapiclient.NewIncidentRankingQueryVO(int32(1001001), int64(123), int64(123)) // IncidentRankingQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetRankingCards(context.Background(), omadacId, siteId).IncidentRankingQueryVO(incidentRankingQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetRankingCards``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRankingCards`: OperationResponseIncidentRankingResultVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetRankingCards`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRankingCardsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **incidentRankingQueryVO** | [**IncidentRankingQueryVO**](IncidentRankingQueryVO.md) |  | 

### Return type

[**OperationResponseIncidentRankingResultVO**](OperationResponseIncidentRankingResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUnresolvedIncidentCount

> OperationResponseActiveIncidentCountVO GetUnresolvedIncidentCount(ctx, omadacId, siteId).Execute()

Get unresolved incident count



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
	resp, r, err := apiClient.IncidentsAPI.GetUnresolvedIncidentCount(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetUnresolvedIncidentCount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUnresolvedIncidentCount`: OperationResponseActiveIncidentCountVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetUnresolvedIncidentCount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUnresolvedIncidentCountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseActiveIncidentCountVO**](OperationResponseActiveIncidentCountVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyAggregateIncidentStatus

> OperationResponseObject ModifyAggregateIncidentStatus(ctx, omadacId, siteId).AnomalyIncidentStatusEditOpenApiVO(anomalyIncidentStatusEditOpenApiVO).Execute()

Modify aggregate incident status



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
	anomalyIncidentStatusEditOpenApiVO := *openapiclient.NewAnomalyIncidentStatusEditOpenApiVO(int64(123), []openapiclient.AnomalyBriefQueryVO{*openapiclient.NewAnomalyBriefQueryVO("01001001", []string{"Object_example"})}, int64(123), int32(123), int32(123)) // AnomalyIncidentStatusEditOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ModifyAggregateIncidentStatus(context.Background(), omadacId, siteId).AnomalyIncidentStatusEditOpenApiVO(anomalyIncidentStatusEditOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ModifyAggregateIncidentStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyAggregateIncidentStatus`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ModifyAggregateIncidentStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyAggregateIncidentStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyIncidentStatusEditOpenApiVO** | [**AnomalyIncidentStatusEditOpenApiVO**](AnomalyIncidentStatusEditOpenApiVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyAnomalyEventSettingForSite

> OperationResponseWithoutResult ModifyAnomalyEventSettingForSite(ctx, omadacId, siteId).AnomalyEventSettingEditOpenApiVO(anomalyEventSettingEditOpenApiVO).Execute()

Modify site incident event setting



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
	anomalyEventSettingEditOpenApiVO := *openapiclient.NewAnomalyEventSettingEditOpenApiVO("01001001") // AnomalyEventSettingEditOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ModifyAnomalyEventSettingForSite(context.Background(), omadacId, siteId).AnomalyEventSettingEditOpenApiVO(anomalyEventSettingEditOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ModifyAnomalyEventSettingForSite``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyAnomalyEventSettingForSite`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ModifyAnomalyEventSettingForSite`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyAnomalyEventSettingForSiteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyEventSettingEditOpenApiVO** | [**AnomalyEventSettingEditOpenApiVO**](AnomalyEventSettingEditOpenApiVO.md) |  | 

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


## ModifyIncidentStatus

> OperationResponseObject ModifyIncidentStatus(ctx, omadacId, siteId).AnomalyListSettingVO(anomalyListSettingVO).Execute()

Modify incident status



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
	anomalyListSettingVO := *openapiclient.NewAnomalyListSettingVO() // AnomalyListSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ModifyIncidentStatus(context.Background(), omadacId, siteId).AnomalyListSettingVO(anomalyListSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ModifyIncidentStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyIncidentStatus`: OperationResponseObject
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ModifyIncidentStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyIncidentStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyListSettingVO** | [**AnomalyListSettingVO**](AnomalyListSettingVO.md) |  | 

### Return type

[**OperationResponseObject**](OperationResponseObject.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyNotification

> OperationResponseSetNotificationOpenApiVO ModifyNotification(ctx, omadacId, siteId).SetNotificationOpenApiVO(setNotificationOpenApiVO).Execute()

Set incident notification info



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
	setNotificationOpenApiVO := *openapiclient.NewSetNotificationOpenApiVO(*openapiclient.NewAlertEmailSettingVO(false), *openapiclient.NewNotificationConfigurationOpenApiVO(map[string]bool{"key": false}, map[string]bool{"key": false}, map[string]bool{"key": false})) // SetNotificationOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ModifyNotification(context.Background(), omadacId, siteId).SetNotificationOpenApiVO(setNotificationOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ModifyNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyNotification`: OperationResponseSetNotificationOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ModifyNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **setNotificationOpenApiVO** | [**SetNotificationOpenApiVO**](SetNotificationOpenApiVO.md) |  | 

### Return type

[**OperationResponseSetNotificationOpenApiVO**](OperationResponseSetNotificationOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifySetting

> OperationResponseWithoutResult ModifySetting(ctx, omadacId, siteId).AnomalyEventSettingEditOpenApiVO(anomalyEventSettingEditOpenApiVO).Execute()

Modify site incident event setting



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
	anomalyEventSettingEditOpenApiVO := *openapiclient.NewAnomalyEventSettingEditOpenApiVO("01001001") // AnomalyEventSettingEditOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ModifySetting(context.Background(), omadacId, siteId).AnomalyEventSettingEditOpenApiVO(anomalyEventSettingEditOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ModifySetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ModifySetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **anomalyEventSettingEditOpenApiVO** | [**AnomalyEventSettingEditOpenApiVO**](AnomalyEventSettingEditOpenApiVO.md) |  | 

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

