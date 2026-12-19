# InsightAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteALLBatchFullChannelDetectHistory**](InsightAPI.md#deleteallbatchfullchanneldetecthistory) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect | Delete all interference detection history
[**DeleteBatchFullChannelDetectHistory**](InsightAPI.md#deletebatchfullchanneldetecthistory) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/{historyId} | Delete the interference detection history
[**ExportBatchFullChannelDetectResultData1**](InsightAPI.md#exportbatchfullchanneldetectresultdata1) | **Get** /openapi/v1/{omadacId}/files/sites/{siteId}/full-channel-detect/{historyId} | Export batch interference detection results
[**ExportFullChannelDetectResult**](InsightAPI.md#exportfullchanneldetectresult) | **Get** /openapi/v1/{omadacId}/files/sites/{siteId}/aps/{apMac}/full-channel-detect/export | Export interference detection results
[**ExportRogueApsGlobal**](InsightAPI.md#exportrogueapsglobal) | **Post** /openapi/v1/{omadacId}/files/neighbors | Export global Rogue AP scan results
[**GetBatchChannelLoadsResult**](InsightAPI.md#getbatchchannelloadsresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/{historyId}/channel-load | Get channel utilization results of batch interference detection
[**GetBatchFullChannelDetectApList**](InsightAPI.md#getbatchfullchanneldetectaplist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/{historyId}/ap-list | Get the AP list of batch interference detection
[**GetBatchFullChannelDetectStatus**](InsightAPI.md#getbatchfullchanneldetectstatus) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/status | Query the interference detection status
[**GetBatchInterferencesResult**](InsightAPI.md#getbatchinterferencesresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/{historyId}/grid/interference | Get batch Interferences result
[**GetBatchWifiInterferencesResult**](InsightAPI.md#getbatchwifiinterferencesresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/{historyId}/grid/wifi-interference | Get Wi-Fi interference results of batch interference detection
[**GetChannelLoadResult**](InsightAPI.md#getchannelloadresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/full-channel-detect/channel-load | Get channel utilization results of interference detection
[**GetDisableFullChannelDetectApMacList**](InsightAPI.md#getdisablefullchanneldetectapmaclist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/batch/info | Get the MAC list of APs that cannot perform interference detection
[**GetFullChannelDetectStatus**](InsightAPI.md#getfullchanneldetectstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/full-channel-detect/status | Get the interference detection status of APs
[**GetFullChannelDetectStatusForWirelessRouter**](InsightAPI.md#getfullchanneldetectstatusforwirelessrouter) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/gateways/{gatewayMac}/full-channel-detect/status | Get the interference detection status of gateway
[**GetGridEnableFullChannelDetectApList**](InsightAPI.md#getgridenablefullchanneldetectaplist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/grid/full-channel-detect/ap-list | Get the list of devices that can perform interference detection by page
[**GetGridFullChannelDetectHistory**](InsightAPI.md#getgridfullchanneldetecthistory) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect/grid/scan-history | Get the interference detection history by page
[**GetGridOswRoutingTable**](InsightAPI.md#getgridoswroutingtable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/routingTable | Get switch routing table
[**GetGridRogueAps**](InsightAPI.md#getgridrogueaps) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/insight/rogueaps | Query the Rogue AP scan results
[**GetGridRouting**](InsightAPI.md#getgridrouting) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/insight/routing/{type} | Get the routing table data interface
[**GetGridStackRoutingTable**](InsightAPI.md#getgridstackroutingtable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/routingTable | Get stack routing table
[**GetGridVpnClientStatus**](InsightAPI.md#getgridvpnclientstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/client | Get VPN Client status list
[**GetGridVpnClientStatusV2**](InsightAPI.md#getgridvpnclientstatusv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/clients | Get VPN client status list
[**GetGridVpnIpSec**](InsightAPI.md#getgridvpnipsec) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/ipsec | Query the vpnStats IPSEC list
[**GetGridVpnS2SPeersStatus**](InsightAPI.md#getgridvpns2speersstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/s2s/{vpnId}/peer | Get VPN Site-to-Site&#39;s peers status list
[**GetGridVpnS2SStatus**](InsightAPI.md#getgridvpns2sstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/s2s | Get VPN site-to-site status list
[**GetGridVpnServerClientsStatus**](InsightAPI.md#getgridvpnserverclientsstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/server/{vpnId}/client | Get VPN Server&#39;s clients status list
[**GetGridVpnServerClientsStatusV2**](InsightAPI.md#getgridvpnserverclientsstatusv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/servers/{vpnId}/clients | Get VPN Server&#39;s clients status list
[**GetGridVpnServerStatus**](InsightAPI.md#getgridvpnserverstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/server | Get VPN Server status list
[**GetGridVpnServerStatusV2**](InsightAPI.md#getgridvpnserverstatusv2) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/servers | Get VPN server status list
[**GetGridVpnTunnel**](InsightAPI.md#getgridvpntunnel) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/setting/vpn/stats/tunnel | Query the vpnStats tunnel list
[**GetGridWidsData**](InsightAPI.md#getgridwidsdata) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/insight/wids | Query the wireless IDS entry list
[**GetGridWifiInterfResult**](InsightAPI.md#getgridwifiinterfresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/full-channel-detect/wlan-interference |  Get Wi-Fi interference results of interference detection
[**GetGridWifiInterfResultForWirelessRouter**](InsightAPI.md#getgridwifiinterfresultforwirelessrouter) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/gateways/{gatewayMac}/full-channel-detect/wlan-interference |  Get Wi-Fi interference results of interference detection
[**GetGridWipsBlackList**](InsightAPI.md#getgridwipsblacklist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/insight/wids/blacklist | Get the dynamic blacklist entry data of wireless IDS
[**GetInterfResult**](InsightAPI.md#getinterfresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/full-channel-detect/grid/interference | Get interference result
[**GetPortForwardStatus**](InsightAPI.md#getportforwardstatus) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/insight/port-forwarding/{type} | Get port forwarding status
[**GetSpectralScanHistoryResult**](InsightAPI.md#getspectralscanhistoryresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/spectral-scan/aps/{apMac}/spectral-scan-result/history | Get history results of environment scanning
[**GetSpectralScanResult**](InsightAPI.md#getspectralscanresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/spectral-scan/aps/{apMac}/spectral-scan-result | Get current results of environment scanning
[**GetStackRoutingTable**](InsightAPI.md#getstackroutingtable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/routing-table | Get stack routing table
[**GetSwitchRoutingTable**](InsightAPI.md#getswitchroutingtable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/routing-table | Get switch routing table
[**RemoveWipsBlackList**](InsightAPI.md#removewipsblacklist) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/insight/wids/blacklist/{mac} | Remove the specified device MAC from the blacklist of the reported device
[**ScanRogueAps**](InsightAPI.md#scanrogueaps) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/rogueaps/scan | Scan Rogue APs
[**StartBatchFullChannelDetect**](InsightAPI.md#startbatchfullchanneldetect) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/full-channel-detect-start | Enable batch interference detection
[**StopSpectralScan**](InsightAPI.md#stopspectralscan) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/spectral-scan-stop | Stop environment scanning
[**TerminateVpnTunnel**](InsightAPI.md#terminatevpntunnel) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/vpn/stats/tunnel/terminate | Terminating VPN tunnel
[**TriggerFullChannelDetect**](InsightAPI.md#triggerfullchanneldetect) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/full-channel-detect-start | Enable interference detection
[**TriggerFullChannelDetectForWirelessRouter**](InsightAPI.md#triggerfullchanneldetectforwirelessrouter) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/gateways/{gatewayMac}/full-channel-detect-start | Enable interference detection
[**TriggerSpectralScan**](InsightAPI.md#triggerspectralscan) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/aps/{apMac}/spectral-scan-start | Enable environment scanning



## DeleteALLBatchFullChannelDetectHistory

> OperationResponseWithoutResult DeleteALLBatchFullChannelDetectHistory(ctx, omadacId, siteId).Execute()

Delete all interference detection history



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
	resp, r, err := apiClient.InsightAPI.DeleteALLBatchFullChannelDetectHistory(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.DeleteALLBatchFullChannelDetectHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteALLBatchFullChannelDetectHistory`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.DeleteALLBatchFullChannelDetectHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteALLBatchFullChannelDetectHistoryRequest struct via the builder pattern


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


## DeleteBatchFullChannelDetectHistory

> OperationResponseWithoutResult DeleteBatchFullChannelDetectHistory(ctx, omadacId, siteId, historyId).Execute()

Delete the interference detection history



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
	historyId := "historyId_example" // string | The ID List of full channel detect

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.DeleteBatchFullChannelDetectHistory(context.Background(), omadacId, siteId, historyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.DeleteBatchFullChannelDetectHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteBatchFullChannelDetectHistory`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.DeleteBatchFullChannelDetectHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBatchFullChannelDetectHistoryRequest struct via the builder pattern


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


## ExportBatchFullChannelDetectResultData1

> OperationResponseWithoutResult ExportBatchFullChannelDetectResultData1(ctx, omadacId, siteId, historyId).Format(format).Execute()

Export batch interference detection results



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
	historyId := "historyId_example" // string | The ID List of full channel detect
	format := int32(56) // int32 | File format. 0: CSV, 1: XLSX

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.ExportBatchFullChannelDetectResultData1(context.Background(), omadacId, siteId, historyId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.ExportBatchFullChannelDetectResultData1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportBatchFullChannelDetectResultData1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.ExportBatchFullChannelDetectResultData1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportBatchFullChannelDetectResultData1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **format** | **int32** | File format. 0: CSV, 1: XLSX | 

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


## ExportFullChannelDetectResult

> OperationResponseWithoutResult ExportFullChannelDetectResult(ctx, omadacId, siteId, apMac).Format(format).Execute()

Export interference detection results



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
	format := int32(56) // int32 | File format. 0: CSV, 1: XLSX

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.ExportFullChannelDetectResult(context.Background(), omadacId, siteId, apMac).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.ExportFullChannelDetectResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportFullChannelDetectResult`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.ExportFullChannelDetectResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiExportFullChannelDetectResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **format** | **int32** | File format. 0: CSV, 1: XLSX | 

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


## ExportRogueApsGlobal

> OperationResponseWithoutResult ExportRogueApsGlobal(ctx, omadacId).RequiredParametersForExportingRogueAPScanResults(requiredParametersForExportingRogueAPScanResults).Execute()

Export global Rogue AP scan results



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
	requiredParametersForExportingRogueAPScanResults := *openapiclient.NewRequiredParametersForExportingRogueAPScanResults() // RequiredParametersForExportingRogueAPScanResults | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.ExportRogueApsGlobal(context.Background(), omadacId).RequiredParametersForExportingRogueAPScanResults(requiredParametersForExportingRogueAPScanResults).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.ExportRogueApsGlobal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportRogueApsGlobal`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.ExportRogueApsGlobal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExportRogueApsGlobalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requiredParametersForExportingRogueAPScanResults** | [**RequiredParametersForExportingRogueAPScanResults**](RequiredParametersForExportingRogueAPScanResults.md) |  | 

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


## GetBatchChannelLoadsResult

> OperationResponseListApChannelLoadResult GetBatchChannelLoadsResult(ctx, omadacId, siteId, historyId).Mac(mac).Execute()

Get channel utilization results of batch interference detection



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
	historyId := "historyId_example" // string | The ID List of full channel detect
	mac := "mac_example" // string | MAC address, like AA-BB-CC-DD-EE-FF

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetBatchChannelLoadsResult(context.Background(), omadacId, siteId, historyId).Mac(mac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetBatchChannelLoadsResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchChannelLoadsResult`: OperationResponseListApChannelLoadResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetBatchChannelLoadsResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchChannelLoadsResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **mac** | **string** | MAC address, like AA-BB-CC-DD-EE-FF | 

### Return type

[**OperationResponseListApChannelLoadResult**](OperationResponseListApChannelLoadResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchFullChannelDetectApList

> OperationResponseBatchFullChannelDetectApListOpenApiVO GetBatchFullChannelDetectApList(ctx, omadacId, siteId, historyId).Execute()

Get the AP list of batch interference detection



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
	historyId := "historyId_example" // string | The ID List of full channel detect

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetBatchFullChannelDetectApList(context.Background(), omadacId, siteId, historyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetBatchFullChannelDetectApList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchFullChannelDetectApList`: OperationResponseBatchFullChannelDetectApListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetBatchFullChannelDetectApList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchFullChannelDetectApListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseBatchFullChannelDetectApListOpenApiVO**](OperationResponseBatchFullChannelDetectApListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchFullChannelDetectStatus

> OperationResponseListBatchFullChannelDetectStatusOpenApiVO GetBatchFullChannelDetectStatus(ctx, omadacId, siteId).QueryBatchFullChannelDetectStatusVO(queryBatchFullChannelDetectStatusVO).Execute()

Query the interference detection status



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
	queryBatchFullChannelDetectStatusVO := *openapiclient.NewQueryBatchFullChannelDetectStatusVO() // QueryBatchFullChannelDetectStatusVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetBatchFullChannelDetectStatus(context.Background(), omadacId, siteId).QueryBatchFullChannelDetectStatusVO(queryBatchFullChannelDetectStatusVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetBatchFullChannelDetectStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchFullChannelDetectStatus`: OperationResponseListBatchFullChannelDetectStatusOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetBatchFullChannelDetectStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchFullChannelDetectStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **queryBatchFullChannelDetectStatusVO** | [**QueryBatchFullChannelDetectStatusVO**](QueryBatchFullChannelDetectStatusVO.md) |  | 

### Return type

[**OperationResponseListBatchFullChannelDetectStatusOpenApiVO**](OperationResponseListBatchFullChannelDetectStatusOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchInterferencesResult

> OperationResponseGridVOApInterference GetBatchInterferencesResult(ctx, omadacId, siteId, historyId).Page(page).PageSize(pageSize).Execute()

Get batch Interferences result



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
	historyId := "historyId_example" // string | The ID List of full channel detect
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetBatchInterferencesResult(context.Background(), omadacId, siteId, historyId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetBatchInterferencesResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchInterferencesResult`: OperationResponseGridVOApInterference
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetBatchInterferencesResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchInterferencesResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApInterference**](OperationResponseGridVOApInterference.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchWifiInterferencesResult

> OperationResponseGridVOBatchWifiInterferenceOpenApiVO GetBatchWifiInterferencesResult(ctx, omadacId, siteId, historyId).FiltersType(filtersType).Page(page).PageSize(pageSize).FiltersRadioId(filtersRadioId).FiltersMac(filtersMac).Execute()

Get Wi-Fi interference results of batch interference detection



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
	historyId := "historyId_example" // string | The ID List of full channel detect
	filtersType := "filtersType_example" // string | Filter query parameters, support field wifi-interference result type. 0: all device; 1: one device.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	filtersRadioId := "filtersRadioId_example" // string | Filter query parameters, support field radio id. 0: 2.4G; 1: 5G; 3:6G. (optional)
	filtersMac := "filtersMac_example" // string | Filter query parameters, support field AP MAC address, like AA-BB-CC-DD-EE-FF. When parameter [filter.type] is 0, this parameter is invalid. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetBatchWifiInterferencesResult(context.Background(), omadacId, siteId, historyId).FiltersType(filtersType).Page(page).PageSize(pageSize).FiltersRadioId(filtersRadioId).FiltersMac(filtersMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetBatchWifiInterferencesResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchWifiInterferencesResult`: OperationResponseGridVOBatchWifiInterferenceOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetBatchWifiInterferencesResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**historyId** | **string** | The ID List of full channel detect | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchWifiInterferencesResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersType** | **string** | Filter query parameters, support field wifi-interference result type. 0: all device; 1: one device. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **filtersRadioId** | **string** | Filter query parameters, support field radio id. 0: 2.4G; 1: 5G; 3:6G. | 
 **filtersMac** | **string** | Filter query parameters, support field AP MAC address, like AA-BB-CC-DD-EE-FF. When parameter [filter.type] is 0, this parameter is invalid. | 

### Return type

[**OperationResponseGridVOBatchWifiInterferenceOpenApiVO**](OperationResponseGridVOBatchWifiInterferenceOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetChannelLoadResult

> OperationResponseApChannelLoadResult GetChannelLoadResult(ctx, omadacId, siteId, apMac).Execute()

Get channel utilization results of interference detection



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetChannelLoadResult(context.Background(), omadacId, siteId, apMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetChannelLoadResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetChannelLoadResult`: OperationResponseApChannelLoadResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetChannelLoadResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetChannelLoadResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseApChannelLoadResult**](OperationResponseApChannelLoadResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDisableFullChannelDetectApMacList

> OperationResponseDisableFullChanDetectApListOpenApiVO GetDisableFullChannelDetectApMacList(ctx, omadacId, siteId).Execute()

Get the MAC list of APs that cannot perform interference detection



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
	resp, r, err := apiClient.InsightAPI.GetDisableFullChannelDetectApMacList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetDisableFullChannelDetectApMacList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDisableFullChannelDetectApMacList`: OperationResponseDisableFullChanDetectApListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetDisableFullChannelDetectApMacList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDisableFullChannelDetectApMacListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseDisableFullChanDetectApListOpenApiVO**](OperationResponseDisableFullChanDetectApListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFullChannelDetectStatus

> OperationResponseApFullChannelScanStatus GetFullChannelDetectStatus(ctx, omadacId, siteId, apMac).Execute()

Get the interference detection status of APs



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetFullChannelDetectStatus(context.Background(), omadacId, siteId, apMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetFullChannelDetectStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFullChannelDetectStatus`: OperationResponseApFullChannelScanStatus
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetFullChannelDetectStatus`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetFullChannelDetectStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseApFullChannelScanStatus**](OperationResponseApFullChannelScanStatus.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFullChannelDetectStatusForWirelessRouter

> OperationResponseWirelessRouterFullChannelScanStatus GetFullChannelDetectStatusForWirelessRouter(ctx, omadacId, siteId, gatewayMac).Execute()

Get the interference detection status of gateway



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetFullChannelDetectStatusForWirelessRouter(context.Background(), omadacId, siteId, gatewayMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetFullChannelDetectStatusForWirelessRouter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFullChannelDetectStatusForWirelessRouter`: OperationResponseWirelessRouterFullChannelScanStatus
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetFullChannelDetectStatusForWirelessRouter`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetFullChannelDetectStatusForWirelessRouterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseWirelessRouterFullChannelScanStatus**](OperationResponseWirelessRouterFullChannelScanStatus.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridEnableFullChannelDetectApList

> OperationResponseGridVOEnableFullChannelDetectApInfoOpenApiVO GetGridEnableFullChannelDetectApList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the list of devices that can perform interference detection by page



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
	resp, r, err := apiClient.InsightAPI.GetGridEnableFullChannelDetectApList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridEnableFullChannelDetectApList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridEnableFullChannelDetectApList`: OperationResponseGridVOEnableFullChannelDetectApInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridEnableFullChannelDetectApList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridEnableFullChannelDetectApListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOEnableFullChannelDetectApInfoOpenApiVO**](OperationResponseGridVOEnableFullChannelDetectApInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridFullChannelDetectHistory

> OperationResponseBatchFullChannelDetectGridBatchFullChannelDetectHistoryOpenApiVO GetGridFullChannelDetectHistory(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the interference detection history by page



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
	resp, r, err := apiClient.InsightAPI.GetGridFullChannelDetectHistory(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridFullChannelDetectHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridFullChannelDetectHistory`: OperationResponseBatchFullChannelDetectGridBatchFullChannelDetectHistoryOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridFullChannelDetectHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridFullChannelDetectHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseBatchFullChannelDetectGridBatchFullChannelDetectHistoryOpenApiVO**](OperationResponseBatchFullChannelDetectGridBatchFullChannelDetectHistoryOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridOswRoutingTable

> OperationResponseGridVOOswRoutingOpenApiVO GetGridOswRoutingTable(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()

Get switch routing table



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 10. (optional) (default to 10)
	sortsDestinationIp := "sortsDestinationIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersType := "filtersType_example" // string | Filter query parameters, support field type (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field destinationIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridOswRoutingTable(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridOswRoutingTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridOswRoutingTable`: OperationResponseGridVOOswRoutingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridOswRoutingTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridOswRoutingTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 10. | [default to 10]
 **sortsDestinationIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersType** | **string** | Filter query parameters, support field type | 
 **searchKey** | **string** | Fuzzy query parameters, support field destinationIp | 

### Return type

[**OperationResponseGridVOOswRoutingOpenApiVO**](OperationResponseGridVOOswRoutingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridRogueAps

> OperationResponseGridVORogueAPScanResultEntry GetGridRogueAps(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Query the Rogue AP scan results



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
	resp, r, err := apiClient.InsightAPI.GetGridRogueAps(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridRogueAps``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridRogueAps`: OperationResponseGridVORogueAPScanResultEntry
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridRogueAps`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridRogueApsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVORogueAPScanResultEntry**](OperationResponseGridVORogueAPScanResultEntry.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridRouting

> OperationResponseGridVOOswRoutingOpenApiVO GetGridRouting(ctx, omadacId, siteId, type_).Page(page).PageSize(pageSize).Execute()

Get the routing table data interface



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
	type_ := "type__example" // string | Device type, the type should be gateway, switch.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridRouting(context.Background(), omadacId, siteId, type_).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridRouting`: OperationResponseGridVOOswRoutingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**type_** | **string** | Device type, the type should be gateway, switch. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridRoutingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswRoutingOpenApiVO**](OperationResponseGridVOOswRoutingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackRoutingTable

> OperationResponseGridVOStackRoutingOpenApiVO GetGridStackRoutingTable(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()

Get stack routing table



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsDestinationIp := "sortsDestinationIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersType := "filtersType_example" // string | Filter query parameters, support field type (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field destinationIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridStackRoutingTable(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridStackRoutingTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackRoutingTable`: OperationResponseGridVOStackRoutingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridStackRoutingTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackRoutingTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsDestinationIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersType** | **string** | Filter query parameters, support field type | 
 **searchKey** | **string** | Fuzzy query parameters, support field destinationIp | 

### Return type

[**OperationResponseGridVOStackRoutingOpenApiVO**](OperationResponseGridVOStackRoutingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnClientStatus

> OperationResponseGridVOVpnTunnelStatusVO GetGridVpnClientStatus(ctx, omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()

Get VPN Client status list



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
	filtersVpnType := "filtersVpnType_example" // string | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 3: OpenVPN; 4: WireGuard.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnClientStatus(context.Background(), omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnClientStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnClientStatus`: OperationResponseGridVOVpnTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnClientStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnClientStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersVpnType** | **string** | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 3: OpenVPN; 4: WireGuard. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOVpnTunnelStatusVO**](OperationResponseGridVOVpnTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnClientStatusV2

> OperationResponseGridVOVpnTunnelStatusVO GetGridVpnClientStatusV2(ctx, omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()

Get VPN client status list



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
	filtersVpnType := "filtersVpnType_example" // string | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 3: OpenVPN; 4: WireGuard.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnClientStatusV2(context.Background(), omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnClientStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnClientStatusV2`: OperationResponseGridVOVpnTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnClientStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnClientStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersVpnType** | **string** | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 3: OpenVPN; 4: WireGuard. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOVpnTunnelStatusVO**](OperationResponseGridVOVpnTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnIpSec

> OperationResponseGridVOOsgVpnIpSecOpenApiVO GetGridVpnIpSec(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Query the vpnStats IPSEC list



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
	resp, r, err := apiClient.InsightAPI.GetGridVpnIpSec(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnIpSec``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnIpSec`: OperationResponseGridVOOsgVpnIpSecOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnIpSec`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnIpSecRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOsgVpnIpSecOpenApiVO**](OperationResponseGridVOOsgVpnIpSecOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnS2SPeersStatus

> OperationResponseGetVpnResponseGridVOVpnTunnelRemoteStatusVO GetGridVpnS2SPeersStatus(ctx, omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()

Get VPN Site-to-Site's peers status list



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
	vpnId := "vpnId_example" // string | VPN ID
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field status. 0: disconnected; 1: connected. (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,remoteIp. (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnS2SPeersStatus(context.Background(), omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnS2SPeersStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnS2SPeersStatus`: OperationResponseGetVpnResponseGridVOVpnTunnelRemoteStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnS2SPeersStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**vpnId** | **string** | VPN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnS2SPeersStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStatus** | **string** | Filter query parameters, support field status. 0: disconnected; 1: connected. | 
 **searchKey** | **string** | Fuzzy query parameters, support field name,remoteIp. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGetVpnResponseGridVOVpnTunnelRemoteStatusVO**](OperationResponseGetVpnResponseGridVOVpnTunnelRemoteStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnS2SStatus

> OperationResponseGetVpnResponseGridVOVpnTunnelStatusVO GetGridVpnS2SStatus(ctx, omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()

Get VPN site-to-site status list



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
	filtersVpnType := "filtersVpnType_example" // string | Filter query parameters, support field vpnType. 2: IPSec; 4: WireGuard.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnS2SStatus(context.Background(), omadacId, siteId).FiltersVpnType(filtersVpnType).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnS2SStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnS2SStatus`: OperationResponseGetVpnResponseGridVOVpnTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnS2SStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnS2SStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersVpnType** | **string** | Filter query parameters, support field vpnType. 2: IPSec; 4: WireGuard. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGetVpnResponseGridVOVpnTunnelStatusVO**](OperationResponseGetVpnResponseGridVOVpnTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnServerClientsStatus

> OperationResponseGridVOVpnTunnelRemoteStatusVO GetGridVpnServerClientsStatus(ctx, omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()

Get VPN Server's clients status list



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
	vpnId := "vpnId_example" // string | VPN ID
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field status. 0: disconnected; 1: connected. (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name,remoteIp. (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnServerClientsStatus(context.Background(), omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnServerClientsStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnServerClientsStatus`: OperationResponseGridVOVpnTunnelRemoteStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnServerClientsStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**vpnId** | **string** | VPN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnServerClientsStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStatus** | **string** | Filter query parameters, support field status. 0: disconnected; 1: connected. | 
 **searchKey** | **string** | Fuzzy query parameters, support field name,remoteIp. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOVpnTunnelRemoteStatusVO**](OperationResponseGridVOVpnTunnelRemoteStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnServerClientsStatusV2

> OperationResponseGridVOVpnTunnelRemoteStatusVO GetGridVpnServerClientsStatusV2(ctx, omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()

Get VPN Server's clients status list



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
	vpnId := "vpnId_example" // string | VPN ID
	filtersStatus := "filtersStatus_example" // string | Filter query parameters, support field status. 0: disconnected; 1: connected. (optional)
	searchKey := "searchKey_example" // string | searchKey (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnServerClientsStatusV2(context.Background(), omadacId, siteId, vpnId).FiltersStatus(filtersStatus).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnServerClientsStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnServerClientsStatusV2`: OperationResponseGridVOVpnTunnelRemoteStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnServerClientsStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**vpnId** | **string** | VPN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnServerClientsStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersStatus** | **string** | Filter query parameters, support field status. 0: disconnected; 1: connected. | 
 **searchKey** | **string** | searchKey | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOVpnTunnelRemoteStatusVO**](OperationResponseGridVOVpnTunnelRemoteStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnServerStatus

> OperationResponseVpnTunnelGridVOVpnTunnelStatusVO GetGridVpnServerStatus(ctx, omadacId, siteId).FiltersVpnType(filtersVpnType).FiltersClientMode(filtersClientMode).SortsActiveClients(sortsActiveClients).SortsClients(sortsClients).Page(page).PageSize(pageSize).Execute()

Get VPN Server status list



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
	filtersVpnType := "filtersVpnType_example" // string | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 2: IPSec; 3: OpenVPN; 4: WireGuard; 5: SSL VPN.
	filtersClientMode := "filtersClientMode_example" // string | Filter query parameters, support field Client mode for VPN user. 0: NEM(Network Extension Mode) ; 1: Client. (optional)
	sortsActiveClients := "sortsActiveClients_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsClients := "sortsClients_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnServerStatus(context.Background(), omadacId, siteId).FiltersVpnType(filtersVpnType).FiltersClientMode(filtersClientMode).SortsActiveClients(sortsActiveClients).SortsClients(sortsClients).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnServerStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnServerStatus`: OperationResponseVpnTunnelGridVOVpnTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnServerStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnServerStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersVpnType** | **string** | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 2: IPSec; 3: OpenVPN; 4: WireGuard; 5: SSL VPN. | 
 **filtersClientMode** | **string** | Filter query parameters, support field Client mode for VPN user. 0: NEM(Network Extension Mode) ; 1: Client. | 
 **sortsActiveClients** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsClients** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseVpnTunnelGridVOVpnTunnelStatusVO**](OperationResponseVpnTunnelGridVOVpnTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnServerStatusV2

> OperationResponseVpnTunnelGridVOVpnTunnelStatusVO GetGridVpnServerStatusV2(ctx, omadacId, siteId).FiltersVpnType(filtersVpnType).FiltersClientMode(filtersClientMode).SortsActiveClients(sortsActiveClients).SortsClients(sortsClients).Page(page).PageSize(pageSize).Execute()

Get VPN server status list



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
	filtersVpnType := "filtersVpnType_example" // string | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 2: IPSec; 3: OpenVPN; 4: WireGuard; 5: SSL VPN.
	filtersClientMode := "filtersClientMode_example" // string | Filter query parameters, support field clientMode. 0: Network Extension Mode; 1: Client. (optional)
	sortsActiveClients := "sortsActiveClients_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	sortsClients := "sortsClients_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridVpnServerStatusV2(context.Background(), omadacId, siteId).FiltersVpnType(filtersVpnType).FiltersClientMode(filtersClientMode).SortsActiveClients(sortsActiveClients).SortsClients(sortsClients).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnServerStatusV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnServerStatusV2`: OperationResponseVpnTunnelGridVOVpnTunnelStatusVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnServerStatusV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnServerStatusV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersVpnType** | **string** | Filter query parameters, support field vpnType. 0: L2TP; 1: PPTP; 2: IPSec; 3: OpenVPN; 4: WireGuard; 5: SSL VPN. | 
 **filtersClientMode** | **string** | Filter query parameters, support field clientMode. 0: Network Extension Mode; 1: Client. | 
 **sortsActiveClients** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **sortsClients** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseVpnTunnelGridVOVpnTunnelStatusVO**](OperationResponseVpnTunnelGridVOVpnTunnelStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVpnTunnel

> OperationResponseGridVOOsgVpnTunnelOpenApiVO GetGridVpnTunnel(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Query the vpnStats tunnel list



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
	resp, r, err := apiClient.InsightAPI.GetGridVpnTunnel(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridVpnTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVpnTunnel`: OperationResponseGridVOOsgVpnTunnelOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridVpnTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridVpnTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOsgVpnTunnelOpenApiVO**](OperationResponseGridVOOsgVpnTunnelOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridWidsData

> OperationResponseGridVOWidsDataOpenApiVO GetGridWidsData(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Query the wireless IDS entry list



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
	resp, r, err := apiClient.InsightAPI.GetGridWidsData(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridWidsData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridWidsData`: OperationResponseGridVOWidsDataOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridWidsData`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridWidsDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOWidsDataOpenApiVO**](OperationResponseGridVOWidsDataOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridWifiInterfResult

> OperationResponseGridVOApWifiInterferenceResult GetGridWifiInterfResult(ctx, omadacId, siteId, apMac).Page(page).PageSize(pageSize).Execute()

 Get Wi-Fi interference results of interference detection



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridWifiInterfResult(context.Background(), omadacId, siteId, apMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridWifiInterfResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridWifiInterfResult`: OperationResponseGridVOApWifiInterferenceResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridWifiInterfResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridWifiInterfResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApWifiInterferenceResult**](OperationResponseGridVOApWifiInterferenceResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridWifiInterfResultForWirelessRouter

> OperationResponseGridVOWirelessRouterWifiInterferenceResult GetGridWifiInterfResultForWirelessRouter(ctx, omadacId, siteId, gatewayMac).Page(page).PageSize(pageSize).Execute()

 Get Wi-Fi interference results of interference detection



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetGridWifiInterfResultForWirelessRouter(context.Background(), omadacId, siteId, gatewayMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridWifiInterfResultForWirelessRouter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridWifiInterfResultForWirelessRouter`: OperationResponseGridVOWirelessRouterWifiInterferenceResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridWifiInterfResultForWirelessRouter`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridWifiInterfResultForWirelessRouterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOWirelessRouterWifiInterferenceResult**](OperationResponseGridVOWirelessRouterWifiInterferenceResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridWipsBlackList

> OperationResponseGridVOWipsBlackListOpenApiVO GetGridWipsBlackList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the dynamic blacklist entry data of wireless IDS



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
	resp, r, err := apiClient.InsightAPI.GetGridWipsBlackList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetGridWipsBlackList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridWipsBlackList`: OperationResponseGridVOWipsBlackListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetGridWipsBlackList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridWipsBlackListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOWipsBlackListOpenApiVO**](OperationResponseGridVOWipsBlackListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInterfResult

> OperationResponseGridVOApInterference GetInterfResult(ctx, omadacId, siteId, apMac).Page(page).PageSize(pageSize).Execute()

Get interference result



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetInterfResult(context.Background(), omadacId, siteId, apMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetInterfResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInterfResult`: OperationResponseGridVOApInterference
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetInterfResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetInterfResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOApInterference**](OperationResponseGridVOApInterference.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPortForwardStatus

> OperationResponseGridVOPortForwardingOpenApiVO GetPortForwardStatus(ctx, omadacId, siteId, type_).Page(page).PageSize(pageSize).Execute()

Get port forwarding status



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
	type_ := "type__example" // string | User/UPnP
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetPortForwardStatus(context.Background(), omadacId, siteId, type_).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetPortForwardStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortForwardStatus`: OperationResponseGridVOPortForwardingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetPortForwardStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**type_** | **string** | User/UPnP | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortForwardStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOPortForwardingOpenApiVO**](OperationResponseGridVOPortForwardingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSpectralScanHistoryResult

> OperationResponseString GetSpectralScanHistoryResult(ctx, omadacId, siteId, apMac).Execute()

Get history results of environment scanning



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetSpectralScanHistoryResult(context.Background(), omadacId, siteId, apMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetSpectralScanHistoryResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpectralScanHistoryResult`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetSpectralScanHistoryResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSpectralScanHistoryResultRequest struct via the builder pattern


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


## GetSpectralScanResult

> OperationResponseSpectralScanVO GetSpectralScanResult(ctx, omadacId, siteId, apMac).Times(times).Execute()

Get current results of environment scanning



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
	times := int32(56) // int32 | The time between the requested spectral scan results.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetSpectralScanResult(context.Background(), omadacId, siteId, apMac).Times(times).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetSpectralScanResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpectralScanResult`: OperationResponseSpectralScanVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetSpectralScanResult`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSpectralScanResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **times** | **int32** | The time between the requested spectral scan results. | 

### Return type

[**OperationResponseSpectralScanVO**](OperationResponseSpectralScanVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackRoutingTable

> OperationResponseGridVOStackRoutingOpenApiVO GetStackRoutingTable(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()

Get stack routing table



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsDestinationIp := "sortsDestinationIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersType := "filtersType_example" // string | Filter query parameters, support field type (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field destinationIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetStackRoutingTable(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetStackRoutingTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackRoutingTable`: OperationResponseGridVOStackRoutingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetStackRoutingTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackRoutingTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsDestinationIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersType** | **string** | Filter query parameters, support field type | 
 **searchKey** | **string** | Fuzzy query parameters, support field destinationIp | 

### Return type

[**OperationResponseGridVOStackRoutingOpenApiVO**](OperationResponseGridVOStackRoutingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchRoutingTable

> OperationResponseGridVOOswRoutingOpenApiVO GetSwitchRoutingTable(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()

Get switch routing table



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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)
	sortsDestinationIp := "sortsDestinationIp_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersType := "filtersType_example" // string | Filter query parameters, support field type (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field destinationIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.GetSwitchRoutingTable(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsDestinationIp(sortsDestinationIp).FiltersType(filtersType).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.GetSwitchRoutingTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchRoutingTable`: OperationResponseGridVOOswRoutingOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.GetSwitchRoutingTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSwitchRoutingTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsDestinationIp** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersType** | **string** | Filter query parameters, support field type | 
 **searchKey** | **string** | Fuzzy query parameters, support field destinationIp | 

### Return type

[**OperationResponseGridVOOswRoutingOpenApiVO**](OperationResponseGridVOOswRoutingOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveWipsBlackList

> OperationResponseWithoutResult RemoveWipsBlackList(ctx, omadacId, siteId, mac).RemoveBlackListOpenApiVO(removeBlackListOpenApiVO).Execute()

Remove the specified device MAC from the blacklist of the reported device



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
	mac := "mac_example" // string | MAC address, like AA-BB-CC-DD-EE-FF
	removeBlackListOpenApiVO := *openapiclient.NewRemoveBlackListOpenApiVO() // RemoveBlackListOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.RemoveWipsBlackList(context.Background(), omadacId, siteId, mac).RemoveBlackListOpenApiVO(removeBlackListOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.RemoveWipsBlackList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemoveWipsBlackList`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.RemoveWipsBlackList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**mac** | **string** | MAC address, like AA-BB-CC-DD-EE-FF | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveWipsBlackListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **removeBlackListOpenApiVO** | [**RemoveBlackListOpenApiVO**](RemoveBlackListOpenApiVO.md) |  | 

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


## ScanRogueAps

> OperationResponseWithoutResult ScanRogueAps(ctx, omadacId, siteId).Execute()

Scan Rogue APs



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
	resp, r, err := apiClient.InsightAPI.ScanRogueAps(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.ScanRogueAps``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScanRogueAps`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.ScanRogueAps`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiScanRogueApsRequest struct via the builder pattern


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


## StartBatchFullChannelDetect

> OperationResponseWithoutResult StartBatchFullChannelDetect(ctx, omadacId, siteId).StartBatchFullChannelDetectCmdOpenApiVO(startBatchFullChannelDetectCmdOpenApiVO).Execute()

Enable batch interference detection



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
	startBatchFullChannelDetectCmdOpenApiVO := *openapiclient.NewStartBatchFullChannelDetectCmdOpenApiVO("SelectType_example") // StartBatchFullChannelDetectCmdOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.StartBatchFullChannelDetect(context.Background(), omadacId, siteId).StartBatchFullChannelDetectCmdOpenApiVO(startBatchFullChannelDetectCmdOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.StartBatchFullChannelDetect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartBatchFullChannelDetect`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.StartBatchFullChannelDetect`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartBatchFullChannelDetectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **startBatchFullChannelDetectCmdOpenApiVO** | [**StartBatchFullChannelDetectCmdOpenApiVO**](StartBatchFullChannelDetectCmdOpenApiVO.md) |  | 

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


## StopSpectralScan

> OperationResponseWithoutResult StopSpectralScan(ctx, omadacId, siteId, apMac).Execute()

Stop environment scanning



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.StopSpectralScan(context.Background(), omadacId, siteId, apMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.StopSpectralScan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StopSpectralScan`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.StopSpectralScan`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiStopSpectralScanRequest struct via the builder pattern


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


## TerminateVpnTunnel

> OperationResponseWithoutResult TerminateVpnTunnel(ctx, omadacId, siteId).OsgVpnTunnelOpenApiVO(osgVpnTunnelOpenApiVO).Execute()

Terminating VPN tunnel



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
	osgVpnTunnelOpenApiVO := *openapiclient.NewOsgVpnTunnelOpenApiVO() // OsgVpnTunnelOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.TerminateVpnTunnel(context.Background(), omadacId, siteId).OsgVpnTunnelOpenApiVO(osgVpnTunnelOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.TerminateVpnTunnel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TerminateVpnTunnel`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.TerminateVpnTunnel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiTerminateVpnTunnelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **osgVpnTunnelOpenApiVO** | [**OsgVpnTunnelOpenApiVO**](OsgVpnTunnelOpenApiVO.md) |  | 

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


## TriggerFullChannelDetect

> OperationResponseWithoutResult TriggerFullChannelDetect(ctx, omadacId, siteId, apMac).FullChanScanCommandOpenApiVO(fullChanScanCommandOpenApiVO).Execute()

Enable interference detection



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
	fullChanScanCommandOpenApiVO := *openapiclient.NewFullChanScanCommandOpenApiVO() // FullChanScanCommandOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.TriggerFullChannelDetect(context.Background(), omadacId, siteId, apMac).FullChanScanCommandOpenApiVO(fullChanScanCommandOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.TriggerFullChannelDetect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TriggerFullChannelDetect`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.TriggerFullChannelDetect`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiTriggerFullChannelDetectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **fullChanScanCommandOpenApiVO** | [**FullChanScanCommandOpenApiVO**](FullChanScanCommandOpenApiVO.md) |  | 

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


## TriggerFullChannelDetectForWirelessRouter

> OperationResponseWithoutResult TriggerFullChannelDetectForWirelessRouter(ctx, omadacId, siteId, gatewayMac).FullChanScanCommandOpenApiVO(fullChanScanCommandOpenApiVO).Execute()

Enable interference detection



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
	fullChanScanCommandOpenApiVO := *openapiclient.NewFullChanScanCommandOpenApiVO() // FullChanScanCommandOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.TriggerFullChannelDetectForWirelessRouter(context.Background(), omadacId, siteId, gatewayMac).FullChanScanCommandOpenApiVO(fullChanScanCommandOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.TriggerFullChannelDetectForWirelessRouter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TriggerFullChannelDetectForWirelessRouter`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.TriggerFullChannelDetectForWirelessRouter`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiTriggerFullChannelDetectForWirelessRouterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **fullChanScanCommandOpenApiVO** | [**FullChanScanCommandOpenApiVO**](FullChanScanCommandOpenApiVO.md) |  | 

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


## TriggerSpectralScan

> OperationResponseWithoutResult TriggerSpectralScan(ctx, omadacId, siteId, apMac).Execute()

Enable environment scanning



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InsightAPI.TriggerSpectralScan(context.Background(), omadacId, siteId, apMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InsightAPI.TriggerSpectralScan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TriggerSpectralScan`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `InsightAPI.TriggerSpectralScan`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiTriggerSpectralScanRequest struct via the builder pattern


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

