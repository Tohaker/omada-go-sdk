# TopologyAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAvailableNetworks**](TopologyAPI.md#getavailablenetworks) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/available-network | Get available network
[**GetAvailableNetworksByVersionHeader**](TopologyAPI.md#getavailablenetworksbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/available-network | Get available network V2
[**GetAvailableVlans**](TopologyAPI.md#getavailablevlans) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/available-vlans | Get available vlans
[**GetAvailableVlansByVersionHeader**](TopologyAPI.md#getavailablevlansbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/available-vlans | Get available VLANs V2
[**GetDeviceLinkTopology**](TopologyAPI.md#getdevicelinktopology) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/devices/{deviceMac}/device-link-topology | Get Device Link Topology
[**GetDeviceLinkTopologyByVersionHeader**](TopologyAPI.md#getdevicelinktopologybyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/devices/{deviceMac}/device-link-topology | Get device link topology V2
[**GetDevicesOfSsid**](TopologyAPI.md#getdevicesofssid) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/ssids/{ssidId}/devices | Search Devices of Ssid in Topology
[**GetDevicesOfSsidByVersionHeader**](TopologyAPI.md#getdevicesofssidbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/ssids/{ssidId}/devices | Search devices of SSID in topology V2
[**GetDevicesOfVlan**](TopologyAPI.md#getdevicesofvlan) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/{networkId}/vlan/{vlan}/devices | Search Devices of Vlan in Topology
[**GetDevicesOfVlanByVersionHeader**](TopologyAPI.md#getdevicesofvlanbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/{networkId}/vlan/{vlan}/devices | Search devices of VLAN in topology V2
[**GetFilterDevicesOfSsid**](TopologyAPI.md#getfilterdevicesofssid) | **Get** /openapi/v3/{omadacId}/sites/{siteId}/topology/ssids/{ssidId}/devices | Filter Devices of Ssid in Topology
[**GetFilterDevicesOfVlan**](TopologyAPI.md#getfilterdevicesofvlan) | **Get** /openapi/v3/{omadacId}/sites/{siteId}/topology/{networkId}/vlan/{vlan}/devices | Filter Devices of Vlan in Topology
[**GetGridAvailableSsids**](TopologyAPI.md#getgridavailablessids) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/available-ssids | Get available ssids
[**GetGridAvailableSsidsByVersionHeader**](TopologyAPI.md#getgridavailablessidsbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/available-ssids | Get available SSIDs V2
[**GetGridDeviceClient**](TopologyAPI.md#getgriddeviceclient) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/search-device-client | Search Device or Client in Topology
[**GetGridDeviceClientByVersionHeader**](TopologyAPI.md#getgriddeviceclientbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/search-device-client | Search device or client in topology V2
[**GetIsolatedAndPreConfigDevices**](TopologyAPI.md#getisolatedandpreconfigdevices) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/isolated-and-pre-config | Get isolated and preconfigured devices
[**GetIsolatedAndPreConfigDevicesByVersionHeader**](TopologyAPI.md#getisolatedandpreconfigdevicesbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/isolated-and-pre-config | Get isolated and preconfigured devices V2
[**GetMultiSiteTopology**](TopologyAPI.md#getmultisitetopology) | **Post** /openapi/v2/{omadacId}/topology/batch | Get multiple site topology
[**GetMultiSiteTopologyByVersionHeader**](TopologyAPI.md#getmultisitetopologybyversionheader) | **Post** /openapi/v1/{omadacId}/topology/batch | Query multiple site topology V2
[**GetTopology**](TopologyAPI.md#gettopology) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology | Get site topology
[**GetTopologyByVersionHeader**](TopologyAPI.md#gettopologybyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology | Get site topology V2
[**GetTopologyClients**](TopologyAPI.md#gettopologyclients) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/devices/{mac}/clients | Get the clients
[**GetTopologyClientsByDevice**](TopologyAPI.md#gettopologyclientsbydevice) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/devices/{mac}/all-clients | Get the clients by device
[**GetTopologyClientsByDeviceByVersionHeader**](TopologyAPI.md#gettopologyclientsbydevicebyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/devices/{mac}/all-clients | Get the clients by device V2
[**GetTopologyClientsByDevices**](TopologyAPI.md#gettopologyclientsbydevices) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/topology/devices/all-clients | Get the clients by devices.
[**GetTopologyClientsByDevicesByVersionHeader**](TopologyAPI.md#gettopologyclientsbydevicesbyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/topology/devices/all-clients | Query the clients by devices V2
[**GetTopologyClientsByVersionHeader**](TopologyAPI.md#gettopologyclientsbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/devices/{mac}/clients | Get the clients V2
[**GetTopologyDiscoveryStatus**](TopologyAPI.md#gettopologydiscoverystatus) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/discovery/status | Get topology discovery status
[**GetTopologyDiscoveryStatusByVersionHeader**](TopologyAPI.md#gettopologydiscoverystatusbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/discovery/status | Get topology discovery status V2
[**GetTopologyNodes**](TopologyAPI.md#gettopologynodes) | **Get** /openapi/v2/{omadacId}/sites/{siteId}/topology/nodes | Get topology nodes
[**GetTopologyNodesByVersionHeader**](TopologyAPI.md#gettopologynodesbyversionheader) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/topology/nodes | Get topology nodes V2
[**GetV3Topology**](TopologyAPI.md#getv3topology) | **Get** /openapi/v3/{omadacId}/sites/{siteId}/topology | Get site topology, version 3
[**RefreshTopology**](TopologyAPI.md#refreshtopology) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/topology | Refresh site topology
[**RefreshTopologyByVersionHeader**](TopologyAPI.md#refreshtopologybyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/topology | Refresh site topology V2
[**SetTopologyNode**](TopologyAPI.md#settopologynode) | **Post** /openapi/v2/{omadacId}/sites/{siteId}/topology/nodes | Set site topology top node
[**SetTopologyNodeByVersionHeader**](TopologyAPI.md#settopologynodebyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/topology/nodes | Set site topology top node V2



## GetAvailableNetworks

> OperationResponseTopologyAvailableNetworkAndSsid GetAvailableNetworks(ctx, omadacId, siteId).Execute()

Get available network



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
	resp, r, err := apiClient.TopologyAPI.GetAvailableNetworks(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetAvailableNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAvailableNetworks`: OperationResponseTopologyAvailableNetworkAndSsid
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetAvailableNetworks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAvailableNetworksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseTopologyAvailableNetworkAndSsid**](OperationResponseTopologyAvailableNetworkAndSsid.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAvailableNetworksByVersionHeader

> OperationResponseTopologyAvailableNetworkAndSsid GetAvailableNetworksByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get available network V2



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
	resp, r, err := apiClient.TopologyAPI.GetAvailableNetworksByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetAvailableNetworksByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAvailableNetworksByVersionHeader`: OperationResponseTopologyAvailableNetworkAndSsid
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetAvailableNetworksByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAvailableNetworksByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseTopologyAvailableNetworkAndSsid**](OperationResponseTopologyAvailableNetworkAndSsid.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAvailableVlans

> OperationResponseTopologyAvailableNetworkAndSsid GetAvailableVlans(ctx, omadacId, siteId).Execute()

Get available vlans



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
	resp, r, err := apiClient.TopologyAPI.GetAvailableVlans(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetAvailableVlans``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAvailableVlans`: OperationResponseTopologyAvailableNetworkAndSsid
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetAvailableVlans`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAvailableVlansRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseTopologyAvailableNetworkAndSsid**](OperationResponseTopologyAvailableNetworkAndSsid.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAvailableVlansByVersionHeader

> OperationResponseTopologyAvailableNetworkAndSsid GetAvailableVlansByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get available VLANs V2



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
	resp, r, err := apiClient.TopologyAPI.GetAvailableVlansByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetAvailableVlansByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAvailableVlansByVersionHeader`: OperationResponseTopologyAvailableNetworkAndSsid
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetAvailableVlansByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAvailableVlansByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseTopologyAvailableNetworkAndSsid**](OperationResponseTopologyAvailableNetworkAndSsid.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceLinkTopology

> OperationResponseListTopologyV3OpenApiNodeVO GetDeviceLinkTopology(ctx, omadacId, siteId, deviceMac).Execute()

Get Device Link Topology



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
	resp, r, err := apiClient.TopologyAPI.GetDeviceLinkTopology(context.Background(), omadacId, siteId, deviceMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDeviceLinkTopology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceLinkTopology`: OperationResponseListTopologyV3OpenApiNodeVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDeviceLinkTopology`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetDeviceLinkTopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListTopologyV3OpenApiNodeVO**](OperationResponseListTopologyV3OpenApiNodeVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDeviceLinkTopologyByVersionHeader

> OperationResponseListTopologyV3OpenApiNodeVO GetDeviceLinkTopologyByVersionHeader(ctx, omadacId, siteId, deviceMac).ApiVersion(apiVersion).Execute()

Get device link topology V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetDeviceLinkTopologyByVersionHeader(context.Background(), omadacId, siteId, deviceMac).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDeviceLinkTopologyByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeviceLinkTopologyByVersionHeader`: OperationResponseListTopologyV3OpenApiNodeVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDeviceLinkTopologyByVersionHeader`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetDeviceLinkTopologyByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListTopologyV3OpenApiNodeVO**](OperationResponseListTopologyV3OpenApiNodeVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevicesOfSsid

> OperationResponseListString GetDevicesOfSsid(ctx, omadacId, siteId, ssidId).Execute()

Search Devices of Ssid in Topology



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
	ssidId := "ssidId_example" // string | SSID ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetDevicesOfSsid(context.Background(), omadacId, siteId, ssidId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDevicesOfSsid``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevicesOfSsid`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDevicesOfSsid`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ssidId** | **string** | SSID ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevicesOfSsidRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListString**](OperationResponseListString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevicesOfSsidByVersionHeader

> OperationResponseListString GetDevicesOfSsidByVersionHeader(ctx, omadacId, siteId, ssidId).ApiVersion(apiVersion).Execute()

Search devices of SSID in topology V2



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
	ssidId := "ssidId_example" // string | SSID ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetDevicesOfSsidByVersionHeader(context.Background(), omadacId, siteId, ssidId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDevicesOfSsidByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevicesOfSsidByVersionHeader`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDevicesOfSsidByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ssidId** | **string** | SSID ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevicesOfSsidByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListString**](OperationResponseListString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevicesOfVlan

> OperationResponseListString GetDevicesOfVlan(ctx, omadacId, siteId, networkId, vlan).Execute()

Search Devices of Vlan in Topology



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
	networkId := "networkId_example" // string | Network ID
	vlan := "vlan_example" // string | VLAN ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetDevicesOfVlan(context.Background(), omadacId, siteId, networkId, vlan).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDevicesOfVlan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevicesOfVlan`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDevicesOfVlan`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**networkId** | **string** | Network ID | 
**vlan** | **string** | VLAN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevicesOfVlanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseListString**](OperationResponseListString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDevicesOfVlanByVersionHeader

> OperationResponseListString GetDevicesOfVlanByVersionHeader(ctx, omadacId, siteId, networkId, vlan).ApiVersion(apiVersion).Execute()

Search devices of VLAN in topology V2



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
	networkId := "networkId_example" // string | Network ID
	vlan := "vlan_example" // string | VLAN ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetDevicesOfVlanByVersionHeader(context.Background(), omadacId, siteId, networkId, vlan).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetDevicesOfVlanByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevicesOfVlanByVersionHeader`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetDevicesOfVlanByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**networkId** | **string** | Network ID | 
**vlan** | **string** | VLAN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDevicesOfVlanByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListString**](OperationResponseListString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFilterDevicesOfSsid

> OperationResponseTopologyFilterDevicesVO GetFilterDevicesOfSsid(ctx, omadacId, siteId, ssidId).Execute()

Filter Devices of Ssid in Topology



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
	ssidId := "ssidId_example" // string | SSID ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetFilterDevicesOfSsid(context.Background(), omadacId, siteId, ssidId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetFilterDevicesOfSsid``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFilterDevicesOfSsid`: OperationResponseTopologyFilterDevicesVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetFilterDevicesOfSsid`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**ssidId** | **string** | SSID ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFilterDevicesOfSsidRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseTopologyFilterDevicesVO**](OperationResponseTopologyFilterDevicesVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFilterDevicesOfVlan

> OperationResponseTopologyFilterDevicesVO GetFilterDevicesOfVlan(ctx, omadacId, siteId, networkId, vlan).Execute()

Filter Devices of Vlan in Topology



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
	networkId := "networkId_example" // string | Network ID
	vlan := "vlan_example" // string | VLAN ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetFilterDevicesOfVlan(context.Background(), omadacId, siteId, networkId, vlan).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetFilterDevicesOfVlan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFilterDevicesOfVlan`: OperationResponseTopologyFilterDevicesVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetFilterDevicesOfVlan`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**networkId** | **string** | Network ID | 
**vlan** | **string** | VLAN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFilterDevicesOfVlanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseTopologyFilterDevicesVO**](OperationResponseTopologyFilterDevicesVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridAvailableSsids

> OperationResponseGridVOTopologySSID GetGridAvailableSsids(ctx, omadacId, siteId).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()

Get available ssids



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetGridAvailableSsids(context.Background(), omadacId, siteId).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetGridAvailableSsids``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridAvailableSsids`: OperationResponseGridVOTopologySSID
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetGridAvailableSsids`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridAvailableSsidsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **searchKey** | **string** | Fuzzy query parameters, support field name | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOTopologySSID**](OperationResponseGridVOTopologySSID.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridAvailableSsidsByVersionHeader

> OperationResponseGridVOTopologySSID GetGridAvailableSsidsByVersionHeader(ctx, omadacId, siteId).SearchKey(searchKey).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()

Get available SSIDs V2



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field name
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetGridAvailableSsidsByVersionHeader(context.Background(), omadacId, siteId).SearchKey(searchKey).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetGridAvailableSsidsByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridAvailableSsidsByVersionHeader`: OperationResponseGridVOTopologySSID
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetGridAvailableSsidsByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridAvailableSsidsByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **searchKey** | **string** | Fuzzy query parameters, support field name | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOTopologySSID**](OperationResponseGridVOTopologySSID.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridDeviceClient

> OperationResponseGridVOTopologyDeviceClient GetGridDeviceClient(ctx, omadacId, siteId).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()

Search Device or Client in Topology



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field 
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetGridDeviceClient(context.Background(), omadacId, siteId).SearchKey(searchKey).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetGridDeviceClient``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridDeviceClient`: OperationResponseGridVOTopologyDeviceClient
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetGridDeviceClient`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridDeviceClientRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **searchKey** | **string** | Fuzzy query parameters, support field  | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOTopologyDeviceClient**](OperationResponseGridVOTopologyDeviceClient.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridDeviceClientByVersionHeader

> OperationResponseGridVOTopologyDeviceClient GetGridDeviceClientByVersionHeader(ctx, omadacId, siteId).SearchKey(searchKey).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()

Search device or client in topology V2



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
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field 
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetGridDeviceClientByVersionHeader(context.Background(), omadacId, siteId).SearchKey(searchKey).ApiVersion(apiVersion).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetGridDeviceClientByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridDeviceClientByVersionHeader`: OperationResponseGridVOTopologyDeviceClient
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetGridDeviceClientByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridDeviceClientByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **searchKey** | **string** | Fuzzy query parameters, support field  | 
 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOTopologyDeviceClient**](OperationResponseGridVOTopologyDeviceClient.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIsolatedAndPreConfigDevices

> OperationResponseTopologyIsolatedAndPreConfigDevice GetIsolatedAndPreConfigDevices(ctx, omadacId, siteId).Execute()

Get isolated and preconfigured devices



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
	resp, r, err := apiClient.TopologyAPI.GetIsolatedAndPreConfigDevices(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetIsolatedAndPreConfigDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIsolatedAndPreConfigDevices`: OperationResponseTopologyIsolatedAndPreConfigDevice
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetIsolatedAndPreConfigDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIsolatedAndPreConfigDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseTopologyIsolatedAndPreConfigDevice**](OperationResponseTopologyIsolatedAndPreConfigDevice.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIsolatedAndPreConfigDevicesByVersionHeader

> OperationResponseTopologyIsolatedAndPreConfigDevice GetIsolatedAndPreConfigDevicesByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get isolated and preconfigured devices V2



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
	resp, r, err := apiClient.TopologyAPI.GetIsolatedAndPreConfigDevicesByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetIsolatedAndPreConfigDevicesByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIsolatedAndPreConfigDevicesByVersionHeader`: OperationResponseTopologyIsolatedAndPreConfigDevice
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetIsolatedAndPreConfigDevicesByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIsolatedAndPreConfigDevicesByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseTopologyIsolatedAndPreConfigDevice**](OperationResponseTopologyIsolatedAndPreConfigDevice.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMultiSiteTopology

> OperationResponseListOperationResponseTopologyOpenApiVO GetMultiSiteTopology(ctx, omadacId).TopologyMultiSiteQueryOpenApiVO(topologyMultiSiteQueryOpenApiVO).Execute()

Get multiple site topology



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
	topologyMultiSiteQueryOpenApiVO := *openapiclient.NewTopologyMultiSiteQueryOpenApiVO([]string{"SiteIds_example"}) // TopologyMultiSiteQueryOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetMultiSiteTopology(context.Background(), omadacId).TopologyMultiSiteQueryOpenApiVO(topologyMultiSiteQueryOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetMultiSiteTopology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMultiSiteTopology`: OperationResponseListOperationResponseTopologyOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetMultiSiteTopology`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMultiSiteTopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **topologyMultiSiteQueryOpenApiVO** | [**TopologyMultiSiteQueryOpenApiVO**](TopologyMultiSiteQueryOpenApiVO.md) |  | 

### Return type

[**OperationResponseListOperationResponseTopologyOpenApiVO**](OperationResponseListOperationResponseTopologyOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMultiSiteTopologyByVersionHeader

> OperationResponseListOperationResponseTopologyOpenApiVO GetMultiSiteTopologyByVersionHeader(ctx, omadacId).ApiVersion(apiVersion).TopologyMultiSiteQueryOpenApiVO(topologyMultiSiteQueryOpenApiVO).Execute()

Query multiple site topology V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	topologyMultiSiteQueryOpenApiVO := *openapiclient.NewTopologyMultiSiteQueryOpenApiVO([]string{"SiteIds_example"}) // TopologyMultiSiteQueryOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetMultiSiteTopologyByVersionHeader(context.Background(), omadacId).ApiVersion(apiVersion).TopologyMultiSiteQueryOpenApiVO(topologyMultiSiteQueryOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetMultiSiteTopologyByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMultiSiteTopologyByVersionHeader`: OperationResponseListOperationResponseTopologyOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetMultiSiteTopologyByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMultiSiteTopologyByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **topologyMultiSiteQueryOpenApiVO** | [**TopologyMultiSiteQueryOpenApiVO**](TopologyMultiSiteQueryOpenApiVO.md) |  | 

### Return type

[**OperationResponseListOperationResponseTopologyOpenApiVO**](OperationResponseListOperationResponseTopologyOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopology

> OperationResponseTopologyOpenApiVO GetTopology(ctx, omadacId, siteId).Execute()

Get site topology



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
	resp, r, err := apiClient.TopologyAPI.GetTopology(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopology`: OperationResponseTopologyOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopology`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseTopologyOpenApiVO**](OperationResponseTopologyOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyByVersionHeader

> OperationResponseTopologyOpenApiVO GetTopologyByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get site topology V2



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
	resp, r, err := apiClient.TopologyAPI.GetTopologyByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyByVersionHeader`: OperationResponseTopologyOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseTopologyOpenApiVO**](OperationResponseTopologyOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClients

> OperationResponseListTopologyClient GetTopologyClients(ctx, omadacId, siteId, mac).Execute()

Get the clients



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClients(context.Background(), omadacId, siteId, mac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClients``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClients`: OperationResponseListTopologyClient
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClients`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetTopologyClientsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListTopologyClient**](OperationResponseListTopologyClient.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClientsByDevice

> OperationResponseListTopologyClientNode GetTopologyClientsByDevice(ctx, omadacId, siteId, mac).FiltersType(filtersType).Execute()

Get the clients by device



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
	filtersType := "filtersType_example" // string | Filter query parameters, support field filter client group type. 0: except ipc; 1: just ipc; 0,1: all client.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClientsByDevice(context.Background(), omadacId, siteId, mac).FiltersType(filtersType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClientsByDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClientsByDevice`: OperationResponseListTopologyClientNode
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClientsByDevice`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetTopologyClientsByDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **filtersType** | **string** | Filter query parameters, support field filter client group type. 0: except ipc; 1: just ipc; 0,1: all client. | 

### Return type

[**OperationResponseListTopologyClientNode**](OperationResponseListTopologyClientNode.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClientsByDeviceByVersionHeader

> OperationResponseListTopologyClientNode GetTopologyClientsByDeviceByVersionHeader(ctx, omadacId, siteId, mac).ApiVersion(apiVersion).Execute()

Get the clients by device V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClientsByDeviceByVersionHeader(context.Background(), omadacId, siteId, mac).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClientsByDeviceByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClientsByDeviceByVersionHeader`: OperationResponseListTopologyClientNode
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClientsByDeviceByVersionHeader`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetTopologyClientsByDeviceByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListTopologyClientNode**](OperationResponseListTopologyClientNode.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClientsByDevices

> OperationResponseListTopologyDeviceClients GetTopologyClientsByDevices(ctx, omadacId, siteId).TopologyClientsQuery(topologyClientsQuery).Execute()

Get the clients by devices.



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
	topologyClientsQuery := *openapiclient.NewTopologyClientsQuery() // TopologyClientsQuery | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClientsByDevices(context.Background(), omadacId, siteId).TopologyClientsQuery(topologyClientsQuery).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClientsByDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClientsByDevices`: OperationResponseListTopologyDeviceClients
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClientsByDevices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyClientsByDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **topologyClientsQuery** | [**TopologyClientsQuery**](TopologyClientsQuery.md) |  | 

### Return type

[**OperationResponseListTopologyDeviceClients**](OperationResponseListTopologyDeviceClients.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClientsByDevicesByVersionHeader

> OperationResponseListTopologyDeviceClients GetTopologyClientsByDevicesByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).TopologyClientsQuery(topologyClientsQuery).Execute()

Query the clients by devices V2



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
	topologyClientsQuery := *openapiclient.NewTopologyClientsQuery() // TopologyClientsQuery | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClientsByDevicesByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).TopologyClientsQuery(topologyClientsQuery).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClientsByDevicesByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClientsByDevicesByVersionHeader`: OperationResponseListTopologyDeviceClients
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClientsByDevicesByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyClientsByDevicesByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **topologyClientsQuery** | [**TopologyClientsQuery**](TopologyClientsQuery.md) |  | 

### Return type

[**OperationResponseListTopologyDeviceClients**](OperationResponseListTopologyDeviceClients.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyClientsByVersionHeader

> OperationResponseListTopologyClient GetTopologyClientsByVersionHeader(ctx, omadacId, siteId, mac).ApiVersion(apiVersion).Execute()

Get the clients V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetTopologyClientsByVersionHeader(context.Background(), omadacId, siteId, mac).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyClientsByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyClientsByVersionHeader`: OperationResponseListTopologyClient
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyClientsByVersionHeader`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetTopologyClientsByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListTopologyClient**](OperationResponseListTopologyClient.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyDiscoveryStatus

> OperationResponse GetTopologyDiscoveryStatus(ctx, omadacId, siteId).Execute()

Get topology discovery status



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
	resp, r, err := apiClient.TopologyAPI.GetTopologyDiscoveryStatus(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyDiscoveryStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyDiscoveryStatus`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyDiscoveryStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyDiscoveryStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyDiscoveryStatusByVersionHeader

> OperationResponseTopologyDiscoveryStatus GetTopologyDiscoveryStatusByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get topology discovery status V2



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
	resp, r, err := apiClient.TopologyAPI.GetTopologyDiscoveryStatusByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyDiscoveryStatusByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyDiscoveryStatusByVersionHeader`: OperationResponseTopologyDiscoveryStatus
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyDiscoveryStatusByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyDiscoveryStatusByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseTopologyDiscoveryStatus**](OperationResponseTopologyDiscoveryStatus.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyNodes

> OperationResponseListTopologyRoot GetTopologyNodes(ctx, omadacId, siteId).Execute()

Get topology nodes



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
	resp, r, err := apiClient.TopologyAPI.GetTopologyNodes(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyNodes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyNodes`: OperationResponseListTopologyRoot
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyNodes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyNodesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListTopologyRoot**](OperationResponseListTopologyRoot.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTopologyNodesByVersionHeader

> OperationResponseListTopologyRoot GetTopologyNodesByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Get topology nodes V2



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
	resp, r, err := apiClient.TopologyAPI.GetTopologyNodesByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetTopologyNodesByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTopologyNodesByVersionHeader`: OperationResponseListTopologyRoot
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetTopologyNodesByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTopologyNodesByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseListTopologyRoot**](OperationResponseListTopologyRoot.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetV3Topology

> OperationResponseTopologyV3OpenApiVO GetV3Topology(ctx, omadacId, siteId).FiltersDeviceStatus(filtersDeviceStatus).Execute()

Get site topology, version 3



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
	filtersDeviceStatus := "filtersDeviceStatus_example" // string | Filter query parameters, support field device status. 0: connected; 1: disconnected; 0,1: both.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.GetV3Topology(context.Background(), omadacId, siteId).FiltersDeviceStatus(filtersDeviceStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.GetV3Topology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetV3Topology`: OperationResponseTopologyV3OpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.GetV3Topology`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetV3TopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **filtersDeviceStatus** | **string** | Filter query parameters, support field device status. 0: connected; 1: disconnected; 0,1: both. | 

### Return type

[**OperationResponseTopologyV3OpenApiVO**](OperationResponseTopologyV3OpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RefreshTopology

> OperationResponse RefreshTopology(ctx, omadacId, siteId).Execute()

Refresh site topology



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
	resp, r, err := apiClient.TopologyAPI.RefreshTopology(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.RefreshTopology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RefreshTopology`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.RefreshTopology`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRefreshTopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RefreshTopologyByVersionHeader

> OperationResponse RefreshTopologyByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).Execute()

Refresh site topology V2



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
	resp, r, err := apiClient.TopologyAPI.RefreshTopologyByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.RefreshTopologyByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RefreshTopologyByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.RefreshTopologyByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRefreshTopologyByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponse**](OperationResponse.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetTopologyNode

> OperationResponse SetTopologyNode(ctx, omadacId, siteId).TopologyRootNode(topologyRootNode).Execute()

Set site topology top node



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
	topologyRootNode := *openapiclient.NewTopologyRootNode("Type_example") // TopologyRootNode | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.SetTopologyNode(context.Background(), omadacId, siteId).TopologyRootNode(topologyRootNode).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.SetTopologyNode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetTopologyNode`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.SetTopologyNode`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetTopologyNodeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **topologyRootNode** | [**TopologyRootNode**](TopologyRootNode.md) |  | 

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


## SetTopologyNodeByVersionHeader

> OperationResponse SetTopologyNodeByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).TopologyRootNode(topologyRootNode).Execute()

Set site topology top node V2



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
	topologyRootNode := *openapiclient.NewTopologyRootNode("Type_example") // TopologyRootNode | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TopologyAPI.SetTopologyNodeByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).TopologyRootNode(topologyRootNode).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TopologyAPI.SetTopologyNodeByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetTopologyNodeByVersionHeader`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `TopologyAPI.SetTopologyNodeByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetTopologyNodeByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **topologyRootNode** | [**TopologyRootNode**](TopologyRootNode.md) |  | 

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

