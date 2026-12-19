# StatisticAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetDevice5MinStatistic**](StatisticAPI.md#getdevice5minstatistic) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/stat/{deviceMac}/5min | Get device statistic data 5 min
[**GetDevice5MinStatisticByVersionHeader**](StatisticAPI.md#getdevice5minstatisticbyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/{deviceMac}/5min | Query device statistic data 5 min V2
[**GetDeviceDailyStatistic**](StatisticAPI.md#getdevicedailystatistic) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/stat/{deviceMac}/daily | Get device statistic data daily
[**GetDeviceDailyStatisticByVersionHeader**](StatisticAPI.md#getdevicedailystatisticbyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/{deviceMac}/daily | Query device statistic data daily V2
[**GetDeviceHourlyStatistic**](StatisticAPI.md#getdevicehourlystatistic) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/stat/{deviceMac}/hourly | Get device statistic data hourly
[**GetDeviceHourlyStatisticByVersionHeader**](StatisticAPI.md#getdevicehourlystatisticbyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/{deviceMac}/hourly | Query device statistic data hourly V2
[**GetOltStatChart**](StatisticAPI.md#getoltstatchart) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/olts/{deviceMac}/chart | Query OLT statistics chart
[**GetOswRankingCards**](StatisticAPI.md#getoswrankingcards) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/health/switches/rankingCards | Get switch ranking cards
[**GetOswRankingCardsList**](StatisticAPI.md#getoswrankingcardslist) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/health/switches/ranking-cards | Fetch switch ranking cards
[**GetOswStackDetailStat**](StatisticAPI.md#getoswstackdetailstat) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/stack/{stackId} | Query switch stack statistics
[**GetStackStatChart**](StatisticAPI.md#getstackstatchart) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/stack/{stackId}/chart | Query stack statistics chart
[**GetSwitchStat**](StatisticAPI.md#getswitchstat) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stat/switches/{deviceMac} | Get switch statistics
[**GetSwitchStatChart**](StatisticAPI.md#getswitchstatchart) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stat/switches/{deviceMac}/chart | Query switch statistics chart



## GetDevice5MinStatistic

> OperationResponseListBaseDeviceStatDTO GetDevice5MinStatistic(ctx, omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()

Get device statistic data 5 min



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDevice5MinStatistic(context.Background(), omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDevice5MinStatistic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevice5MinStatistic`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDevice5MinStatistic`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevice5MinStatisticRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevice5MinStatisticByVersionHeader

> OperationResponseListBaseDeviceStatDTO GetDevice5MinStatisticByVersionHeader(ctx, omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()

Query device statistic data 5 min V2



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDevice5MinStatisticByVersionHeader(context.Background(), omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDevice5MinStatisticByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevice5MinStatisticByVersionHeader`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDevice5MinStatisticByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevice5MinStatisticByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceDailyStatistic

> OperationResponseListBaseDeviceStatDTO GetDeviceDailyStatistic(ctx, omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()

Get device statistic data daily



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDeviceDailyStatistic(context.Background(), omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDeviceDailyStatistic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceDailyStatistic`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDeviceDailyStatistic`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceDailyStatisticRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceDailyStatisticByVersionHeader

> OperationResponseListBaseDeviceStatDTO GetDeviceDailyStatisticByVersionHeader(ctx, omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()

Query device statistic data daily V2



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDeviceDailyStatisticByVersionHeader(context.Background(), omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDeviceDailyStatisticByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceDailyStatisticByVersionHeader`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDeviceDailyStatisticByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceDailyStatisticByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceHourlyStatistic

> OperationResponseListBaseDeviceStatDTO GetDeviceHourlyStatistic(ctx, omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()

Get device statistic data hourly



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDeviceHourlyStatistic(context.Background(), omadacId, siteId, deviceMac).Type_(type_).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDeviceHourlyStatistic``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceHourlyStatistic`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDeviceHourlyStatistic`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceHourlyStatisticRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceHourlyStatisticByVersionHeader

> OperationResponseListBaseDeviceStatDTO GetDeviceHourlyStatisticByVersionHeader(ctx, omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()

Query device statistic data hourly V2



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
	type_ := "type__example" // string | Device Type. Supported type: ap, gateway, switch, olt.
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	statQueryVO := *openapiclient.NewStatQueryVO([]string{"Attrs_example"}, int64(123), int64(123)) // StatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetDeviceHourlyStatisticByVersionHeader(context.Background(), omadacId, siteId, deviceMac).Type_(type_).ApiVersion(apiVersion).StatQueryVO(statQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetDeviceHourlyStatisticByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceHourlyStatisticByVersionHeader`: OperationResponseListBaseDeviceStatDTO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetDeviceHourlyStatisticByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceHourlyStatisticByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **type_** | **string** | Device Type. Supported type: ap, gateway, switch, olt. | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **statQueryVO** | [**StatQueryVO**](StatQueryVO.md) |  | 

### Return type

[**OperationResponseListBaseDeviceStatDTO**](OperationResponseListBaseDeviceStatDTO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOltStatChart

> OperationResponseOltStatOpenApiVO GetOltStatChart(ctx, omadacId, siteId, deviceMac).OltStatQueryOpenApiDTO(oltStatQueryOpenApiDTO).Execute()

Query OLT statistics chart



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
	oltStatQueryOpenApiDTO := *openapiclient.NewOltStatQueryOpenApiDTO([]string{"Attrs_example"}, int64(123), int64(123)) // OltStatQueryOpenApiDTO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetOltStatChart(context.Background(), omadacId, siteId, deviceMac).OltStatQueryOpenApiDTO(oltStatQueryOpenApiDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetOltStatChart``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOltStatChart`: OperationResponseOltStatOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetOltStatChart`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOltStatChartRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oltStatQueryOpenApiDTO** | [**OltStatQueryOpenApiDTO**](OltStatQueryOpenApiDTO.md) |  | 

### Return type

[**OperationResponseOltStatOpenApiVO**](OperationResponseOltStatOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswRankingCards

> OperationResponseOswRankingCardsOpenApiVO GetOswRankingCards(ctx, omadacId, siteId).TimeQueryOpenApiVO(timeQueryOpenApiVO).Execute()

Get switch ranking cards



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
	timeQueryOpenApiVO := *openapiclient.NewTimeQueryOpenApiVO(int64(123), int64(123)) // TimeQueryOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetOswRankingCards(context.Background(), omadacId, siteId).TimeQueryOpenApiVO(timeQueryOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetOswRankingCards``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswRankingCards`: OperationResponseOswRankingCardsOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetOswRankingCards`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswRankingCardsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **timeQueryOpenApiVO** | [**TimeQueryOpenApiVO**](TimeQueryOpenApiVO.md) |  | 

### Return type

[**OperationResponseOswRankingCardsOpenApiVO**](OperationResponseOswRankingCardsOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswRankingCardsList

> OperationResponseOswRankingCardsOpenApiVO GetOswRankingCardsList(ctx, omadacId, siteId).TimeQueryOpenApiVO(timeQueryOpenApiVO).Execute()

Fetch switch ranking cards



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
	timeQueryOpenApiVO := *openapiclient.NewTimeQueryOpenApiVO(int64(123), int64(123)) // TimeQueryOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetOswRankingCardsList(context.Background(), omadacId, siteId).TimeQueryOpenApiVO(timeQueryOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetOswRankingCardsList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswRankingCardsList`: OperationResponseOswRankingCardsOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetOswRankingCardsList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswRankingCardsListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **timeQueryOpenApiVO** | [**TimeQueryOpenApiVO**](TimeQueryOpenApiVO.md) |  | 

### Return type

[**OperationResponseOswRankingCardsOpenApiVO**](OperationResponseOswRankingCardsOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackDetailStat

> OperationResponseListOswStackDetailStatVO GetOswStackDetailStat(ctx, omadacId, siteId, stackId).OswStackStatQueryVO(oswStackStatQueryVO).Execute()

Query switch stack statistics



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
	oswStackStatQueryVO := *openapiclient.NewOswStackStatQueryVO([]string{"Attrs_example"}, int64(123), int32(123), int64(123)) // OswStackStatQueryVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetOswStackDetailStat(context.Background(), omadacId, siteId, stackId).OswStackStatQueryVO(oswStackStatQueryVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetOswStackDetailStat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackDetailStat`: OperationResponseListOswStackDetailStatVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetOswStackDetailStat`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswStackDetailStatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackStatQueryVO** | [**OswStackStatQueryVO**](OswStackStatQueryVO.md) |  | 

### Return type

[**OperationResponseListOswStackDetailStatVO**](OperationResponseListOswStackDetailStatVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackStatChart

> OperationResponseListOswStackMemberStatVO GetStackStatChart(ctx, omadacId, siteId, stackId).OswStackStatQueryOpenApiDTO(oswStackStatQueryOpenApiDTO).Execute()

Query stack statistics chart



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
	oswStackStatQueryOpenApiDTO := *openapiclient.NewOswStackStatQueryOpenApiDTO([]string{"Attrs_example"}, int64(123), int64(123)) // OswStackStatQueryOpenApiDTO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetStackStatChart(context.Background(), omadacId, siteId, stackId).OswStackStatQueryOpenApiDTO(oswStackStatQueryOpenApiDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetStackStatChart``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackStatChart`: OperationResponseListOswStackMemberStatVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetStackStatChart`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackStatChartRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackStatQueryOpenApiDTO** | [**OswStackStatQueryOpenApiDTO**](OswStackStatQueryOpenApiDTO.md) |  | 

### Return type

[**OperationResponseListOswStackMemberStatVO**](OperationResponseListOswStackMemberStatVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchStat

> OperationResponseStatisticsOswVO GetSwitchStat(ctx, omadacId, siteId, deviceMac).Execute()

Get switch statistics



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetSwitchStat(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetSwitchStat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchStat`: OperationResponseStatisticsOswVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetSwitchStat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSwitchStatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseStatisticsOswVO**](OperationResponseStatisticsOswVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchStatChart

> OperationResponseOswStatOpenApiVO GetSwitchStatChart(ctx, omadacId, siteId, deviceMac).OswStatQueryOpenApiDTO(oswStatQueryOpenApiDTO).Execute()

Query switch statistics chart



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
	oswStatQueryOpenApiDTO := *openapiclient.NewOswStatQueryOpenApiDTO([]string{"Attrs_example"}, int64(123), int64(123)) // OswStatQueryOpenApiDTO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StatisticAPI.GetSwitchStatChart(context.Background(), omadacId, siteId, deviceMac).OswStatQueryOpenApiDTO(oswStatQueryOpenApiDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StatisticAPI.GetSwitchStatChart``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchStatChart`: OperationResponseOswStatOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StatisticAPI.GetSwitchStatChart`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**deviceMac** | **string** | Device MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSwitchStatChartRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStatQueryOpenApiDTO** | [**OswStatQueryOpenApiDTO**](OswStatQueryOpenApiDTO.md) |  | 

### Return type

[**OperationResponseOswStatOpenApiVO**](OperationResponseOswStatOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

