# StackAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BatchApplyStackNetworks**](StackAPI.md#batchapplystacknetworks) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/networks | Batch modify stack VLAN interface status
[**BatchModifyOswStackPorts**](StackAPI.md#batchmodifyoswstackports) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ports/config | Batch modify stack port
[**BatchModifySwitchStackPortSetting**](StackAPI.md#batchmodifyswitchstackportsetting) | **Patch** /openapi/v2/{omadacId}/sites/{siteId}/stacks/{stackId}/multi-ports/config | Batch modify stack port V2
[**BatchModifySwitchStackPortSettingByVersionHeader**](StackAPI.md#batchmodifyswitchstackportsettingbyversionheader) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/multi-ports/config | Batch modify stack port V2
[**CancelStackCableTest**](StackAPI.md#cancelstackcabletest) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/cancel | Cancel stack cable test
[**CreateForceProvision**](StackAPI.md#createforceprovision) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stacks/{stackId}/force-provision | Force provision stack
[**CreateForget**](StackAPI.md#createforget) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stacks/{stackId}/forget | Forget stack
[**CreateInstanceDetail**](StackAPI.md#createinstancedetail) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/stp/instance-detail | Query stack STP Instance details
[**CreateLoopbackInterfaceDeprecated**](StackAPI.md#createloopbackinterfacedeprecated) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/loopback-interface | Create Stack Loopback Interface
[**CreateOswStack**](StackAPI.md#createoswstack) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks | Create switch stack
[**CreateStackLoopbackInterface**](StackAPI.md#createstackloopbackinterface) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/loopback-interface | Create stack loopback interface
[**CreateStackStaticRouting**](StackAPI.md#createstackstaticrouting) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/staticRoutings | Create stack staticRouting
[**CreateStackStaticRoutingNew**](StackAPI.md#createstackstaticroutingnew) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/static-routings | Create stack static routing
[**CreateStackVrf**](StackAPI.md#createstackvrf) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/vrfs | Create new stack vrf
[**DeleteLoopbackInterfaceDeprecated**](StackAPI.md#deleteloopbackinterfacedeprecated) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/loopback-interface/{loopbackInterfaceId} | Delete Stack Loopback Interface
[**DeleteOswStack**](StackAPI.md#deleteoswstack) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId} | Delete switch stack
[**DeleteStackLoopbackInterface**](StackAPI.md#deletestackloopbackinterface) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/loopback-interface/{loopbackInterfaceId} | Delete stack loopback interface
[**DeleteStackStaticRouting**](StackAPI.md#deletestackstaticrouting) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/staticRoutings/{staticRoutingId} | Delete stack staticRouting
[**DeleteStackStaticRoutingNew**](StackAPI.md#deletestackstaticroutingnew) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/static-routings/{staticRoutingId} | Delete stack static routing
[**DeleteStackVrf**](StackAPI.md#deletestackvrf) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/vrfs/{vrfId} | Delete an existing stack vrf
[**DeleteSwitchStackLagSetting**](StackAPI.md#deleteswitchstacklagsetting) | **Delete** /openapi/v2/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId} | Delete stack lag V2
[**DeleteSwitchStackLagSettingByVersionHeader**](StackAPI.md#deleteswitchstacklagsettingbyversionheader) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId} | Delete stack LAG V2
[**DetectSwitchStackMembers**](StackAPI.md#detectswitchstackmembers) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/detect/{stackId} | Detect switch stack members
[**DetectSwitchStackMembersForAllStacks**](StackAPI.md#detectswitchstackmembersforallstacks) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/detect | Detect switch stacks members for all stacks
[**DownloadStackDeviceInfo**](StackAPI.md#downloadstackdeviceinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/downloadDeviceInfo | Download stack device info.
[**ForceProvisionStack**](StackAPI.md#forceprovisionstack) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stack/{stackId}/forceProvision | Force provision stack
[**ForgetStack**](StackAPI.md#forgetstack) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stack/{stackId}/forget | Forget stack
[**GetBrief**](StackAPI.md#getbrief) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/interfaces/brief | List stack brief interfaces
[**GetDownloadDeviceInfo**](StackAPI.md#getdownloaddeviceinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/download-device-info | Download stack device information
[**GetGridDiscoveryStackList**](StackAPI.md#getgriddiscoverystacklist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/discovery | Get discovery stack list
[**GetGridOswStackList**](StackAPI.md#getgridoswstacklist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks | Get stack list
[**GetGridStackDhcpUserList**](StackAPI.md#getgridstackdhcpuserlist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/dhcp/user-list | Get stack dhcp user list
[**GetGridStackLldpNeighborTable**](StackAPI.md#getgridstacklldpneighbortable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/lldp-neighbors | Get stack lldp neighbor table
[**GetGridStackOspfNeighborTable**](StackAPI.md#getgridstackospfneighbortable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/ospf-neighbors | Get stack ospf neighbor table
[**GetGridStackPortAndLagNetworks**](StackAPI.md#getgridstackportandlagnetworks) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/port-lag-networks | Get the networks used on stack&#39;s ports and lags
[**GetGridStackPortAndLagNetworksDetail**](StackAPI.md#getgridstackportandlagnetworksdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/networks-detail | Get the networks detail (including the VLAN related ports and lags info) used on stack&#39;s ports and lags
[**GetGridStackStaticRouting**](StackAPI.md#getgridstackstaticrouting) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/staticRoutings | Get grid stack staticRouting
[**GetGridStackStaticRoutingNew**](StackAPI.md#getgridstackstaticroutingnew) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/static-routings | Get stack static routing list
[**GetInfo**](StackAPI.md#getinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ddm/info | Get stack DDM info
[**GetInterfaces**](StackAPI.md#getinterfaces) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/interfaces | List stack interfaces
[**GetLldpNeighbors**](StackAPI.md#getlldpneighbors) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lldp-neighbors | Get stack LLDP neighbor table
[**GetOspfNeighbors**](StackAPI.md#getospfneighbors) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ospf-neighbors | Get stack OSPF neighbor table
[**GetOswStackDDMInfo**](StackAPI.md#getoswstackddminfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/ddm/info | Get stack ddm info.
[**GetOswStackDetail**](StackAPI.md#getoswstackdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId} | Get stack detail
[**GetOswStackLag**](StackAPI.md#getoswstacklag) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId} | Get stack LAG
[**GetOswStackLagList**](StackAPI.md#getoswstacklaglist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lags | Get stack LAG list
[**GetOswStackPortList**](StackAPI.md#getoswstackportlist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ports | Get stack port list
[**GetRpvstInstancesDetail**](StackAPI.md#getrpvstinstancesdetail) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/stp/instance-detail | Get Stack StpInstanceDetail
[**GetSdmUsed**](StackAPI.md#getsdmused) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/sdm-used | Get the used sdm template num on the stack
[**GetStackCableTestFullResults**](StackAPI.md#getstackcabletestfullresults) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/full-results | Get stack cable test full results
[**GetStackCableTestIncrementResults**](StackAPI.md#getstackcabletestincrementresults) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/increment-results | Get stack cable test increment results
[**GetStackCableTestLogs**](StackAPI.md#getstackcabletestlogs) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/logs | Get stack cable test logs
[**GetStackCableTestPorts**](StackAPI.md#getstackcabletestports) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/ports | Get the port list of stack used for cable test
[**GetStackGridVrf**](StackAPI.md#getstackgridvrf) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/vrfs | Get stack vrf page
[**GetStackLagUsedFunctions**](StackAPI.md#getstacklagusedfunctions) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId}/used-functions | List functions using the specified stack LAG
[**GetStackNetworkList**](StackAPI.md#getstacknetworklist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/networks | Get stack VLAN interface list
[**GetStackPortAndLagNetwork**](StackAPI.md#getstackportandlagnetwork) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/port-lag-networks/{networkId}/vlan/{vlan} | Get the stack&#39;s ports and lags that the network affects
[**GetStackRememberMe**](StackAPI.md#getstackrememberme) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/remember | Get stack remember config
[**GetStackRpvstInstances**](StackAPI.md#getstackrpvstinstances) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/rpvst-instances | Get Stack Rpvst Instances
[**GetStackTopology**](StackAPI.md#getstacktopology) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/topology | Get stack topology
[**GetStackUsedSdmNum**](StackAPI.md#getstackusedsdmnum) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/sdm-used | Get the used sdm template num on the stack
[**GetStackableSwitches**](StackAPI.md#getstackableswitches) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/switches | Get stackable switches
[**GetStacksRpvstInstances**](StackAPI.md#getstacksrpvstinstances) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/rpvst-instances | Get stack Rpvst Instances
[**GetUserList**](StackAPI.md#getuserlist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/dhcp/user-list | Get stack DHCP user list
[**ListStackBriefInterfaces**](StackAPI.md#liststackbriefinterfaces) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/interfaces/brief | List Stack Brief Interfaces
[**ListStackInterfaceRuntime**](StackAPI.md#liststackinterfaceruntime) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/interfaces/runtime | List stack interface runtime information
[**ListStackInterfaces**](StackAPI.md#liststackinterfaces) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/interfaces | List Stack Interfaces
[**LocateOswStack**](StackAPI.md#locateoswstack) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stacks/{stackId}/locate | Locate switch stack
[**ModifyLoopbackInterface**](StackAPI.md#modifyloopbackinterface) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/loopback-interface/{loopbackInterfaceId} | Modify stack loopback interface
[**ModifyLoopbackInterfaceDeprecated**](StackAPI.md#modifyloopbackinterfacedeprecated) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/loopback-interface/{loopbackInterfaceId} | Modify Stack Loopback Interface
[**ModifyOswStack**](StackAPI.md#modifyoswstack) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId} | Modify switch stack
[**ModifyOswStackDetail**](StackAPI.md#modifyoswstackdetail) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/config | Modify stack detail
[**ModifyPmtudStatusDeprecated**](StackAPI.md#modifypmtudstatusdeprecated) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stack/{stackId}/interfaces/pmtud | Modify Stack Path MTU Discovery
[**ModifyStackLoopbackControl**](StackAPI.md#modifystackloopbackcontrol) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/config/loopback | Modify stack loopback control
[**ModifyStackNetwork**](StackAPI.md#modifystacknetwork) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/networks/{networkId} | Modify stack VLAN interface
[**ModifyStackPmtudStatus**](StackAPI.md#modifystackpmtudstatus) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/interfaces/pmtud | Modify stack Path MTU discovery
[**ModifyStackRememberMe**](StackAPI.md#modifystackrememberme) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/remember | Modify stack remember config
[**ModifyStackStaticRouting**](StackAPI.md#modifystackstaticrouting) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/staticRoutings/{staticRoutingId} | Modify stack staticRouting
[**ModifyStackStaticRoutingNew**](StackAPI.md#modifystackstaticroutingnew) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/static-routings/{staticRoutingId} | Modify stack static routing
[**ModifyStackVrf**](StackAPI.md#modifystackvrf) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/vrfs/{vrfId} | Modify an existing stack vrf
[**ModifySwitchStackLagSetting**](StackAPI.md#modifyswitchstacklagsetting) | **Patch** /openapi/v2/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId} | Modify stack lag V2
[**ModifySwitchStackLagSettingByVersionHeader**](StackAPI.md#modifyswitchstacklagsettingbyversionheader) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/lags/{lagId} | Modify stack LAG V2
[**ModifySwitchStackPortSetting**](StackAPI.md#modifyswitchstackportsetting) | **Patch** /openapi/v2/{omadacId}/sites/{siteId}/stacks/{stackId}/ports/{port} | Modify stack port V2
[**ModifySwitchStackPortSettingByVersionHeader**](StackAPI.md#modifyswitchstackportsettingbyversionheader) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/stacks/{stackId}/ports/{port} | Modify stack port V2
[**RebootOswStack**](StackAPI.md#rebootoswstack) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cmd/stacks/{stackId}/reboot | Reboot switch stack
[**StartStackCableTest**](StackAPI.md#startstackcabletest) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/stacks/{stackId}/start | Start stack cable test



## BatchApplyStackNetworks

> OperationResponseWithoutResult BatchApplyStackNetworks(ctx, omadacId, siteId, stackId).BatchApplyStackNetworkOpenApiVO(batchApplyStackNetworkOpenApiVO).Execute()

Batch modify stack VLAN interface status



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
	batchApplyStackNetworkOpenApiVO := *openapiclient.NewBatchApplyStackNetworkOpenApiVO([]openapiclient.OswNetworkBaseOpenApi{*openapiclient.NewOswNetworkBaseOpenApi("Id_example", int32(123))}) // BatchApplyStackNetworkOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.BatchApplyStackNetworks(context.Background(), omadacId, siteId, stackId).BatchApplyStackNetworkOpenApiVO(batchApplyStackNetworkOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.BatchApplyStackNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchApplyStackNetworks`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.BatchApplyStackNetworks`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchApplyStackNetworksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchApplyStackNetworkOpenApiVO** | [**BatchApplyStackNetworkOpenApiVO**](BatchApplyStackNetworkOpenApiVO.md) |  | 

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


## BatchModifyOswStackPorts

> OperationResponseWithoutResult BatchModifyOswStackPorts(ctx, omadacId, siteId, stackId).BatchStackPortSettingOpenApiVO(batchStackPortSettingOpenApiVO).Execute()

Batch modify stack port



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
	batchStackPortSettingOpenApiVO := *openapiclient.NewBatchStackPortSettingOpenApiVO([]openapiclient.OswStackUnitVO{*openapiclient.NewOswStackUnitVO("Mac_example", []openapiclient.OswStandPortVO{*openapiclient.NewOswStandPortVO(int32(123), int32(123), int32(123))}, int32(123))}) // BatchStackPortSettingOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.BatchModifyOswStackPorts(context.Background(), omadacId, siteId, stackId).BatchStackPortSettingOpenApiVO(batchStackPortSettingOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.BatchModifyOswStackPorts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyOswStackPorts`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.BatchModifyOswStackPorts`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchModifyOswStackPortsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchStackPortSettingOpenApiVO** | [**BatchStackPortSettingOpenApiVO**](BatchStackPortSettingOpenApiVO.md) |  | 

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


## BatchModifySwitchStackPortSetting

> OperationResponseWithoutResult BatchModifySwitchStackPortSetting(ctx, omadacId, siteId, stackId).BatchStackPortSettingVO(batchStackPortSettingVO).Execute()

Batch modify stack port V2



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
	batchStackPortSettingVO := *openapiclient.NewBatchStackPortSettingVO([]openapiclient.OswStackUnitVO{*openapiclient.NewOswStackUnitVO("Mac_example", []openapiclient.OswStandPortVO{*openapiclient.NewOswStandPortVO(int32(123), int32(123), int32(123))}, int32(123))}) // BatchStackPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.BatchModifySwitchStackPortSetting(context.Background(), omadacId, siteId, stackId).BatchStackPortSettingVO(batchStackPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.BatchModifySwitchStackPortSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifySwitchStackPortSetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.BatchModifySwitchStackPortSetting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchModifySwitchStackPortSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchStackPortSettingVO** | [**BatchStackPortSettingVO**](BatchStackPortSettingVO.md) |  | 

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


## BatchModifySwitchStackPortSettingByVersionHeader

> OperationResponseWithoutResult BatchModifySwitchStackPortSettingByVersionHeader(ctx, omadacId, siteId, stackId).ApiVersion(apiVersion).BatchStackPortSettingVO(batchStackPortSettingVO).Execute()

Batch modify stack port V2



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
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	batchStackPortSettingVO := *openapiclient.NewBatchStackPortSettingVO([]openapiclient.OswStackUnitVO{*openapiclient.NewOswStackUnitVO("Mac_example", []openapiclient.OswStandPortVO{*openapiclient.NewOswStandPortVO(int32(123), int32(123), int32(123))}, int32(123))}) // BatchStackPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.BatchModifySwitchStackPortSettingByVersionHeader(context.Background(), omadacId, siteId, stackId).ApiVersion(apiVersion).BatchStackPortSettingVO(batchStackPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.BatchModifySwitchStackPortSettingByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifySwitchStackPortSettingByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.BatchModifySwitchStackPortSettingByVersionHeader`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchModifySwitchStackPortSettingByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **batchStackPortSettingVO** | [**BatchStackPortSettingVO**](BatchStackPortSettingVO.md) |  | 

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


## CancelStackCableTest

> OperationResponseWithoutResult CancelStackCableTest(ctx, omadacId, siteId, stackId).Execute()

Cancel stack cable test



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CancelStackCableTest(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CancelStackCableTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelStackCableTest`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CancelStackCableTest`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCancelStackCableTestRequest struct via the builder pattern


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


## CreateForceProvision

> OperationResponseWithoutResult CreateForceProvision(ctx, omadacId, siteId, stackId).Execute()

Force provision stack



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateForceProvision(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateForceProvision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateForceProvision`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateForceProvision`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateForceProvisionRequest struct via the builder pattern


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


## CreateForget

> OperationResponseWithoutResult CreateForget(ctx, omadacId, siteId, stackId).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()

Forget stack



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
	forgetDeviceOpenApiVO := *openapiclient.NewForgetDeviceOpenApiVO() // ForgetDeviceOpenApiVO |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateForget(context.Background(), omadacId, siteId, stackId).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateForget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateForget`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateForget`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateForgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **forgetDeviceOpenApiVO** | [**ForgetDeviceOpenApiVO**](ForgetDeviceOpenApiVO.md) |  | 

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


## CreateInstanceDetail

> OperationResponseStpInstanceDetailResponseVO CreateInstanceDetail(ctx, omadacId, siteId, stackId).StpInstanceDetailVO(stpInstanceDetailVO).Execute()

Query stack STP Instance details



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
	stpInstanceDetailVO := *openapiclient.NewStpInstanceDetailVO(int32(123)) // StpInstanceDetailVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateInstanceDetail(context.Background(), omadacId, siteId, stackId).StpInstanceDetailVO(stpInstanceDetailVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateInstanceDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateInstanceDetail`: OperationResponseStpInstanceDetailResponseVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateInstanceDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateInstanceDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **stpInstanceDetailVO** | [**StpInstanceDetailVO**](StpInstanceDetailVO.md) |  | 

### Return type

[**OperationResponseStpInstanceDetailResponseVO**](OperationResponseStpInstanceDetailResponseVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateLoopbackInterfaceDeprecated

> OperationResponseOswLoopbackInterfaceResultOpenApiVO CreateLoopbackInterfaceDeprecated(ctx, omadacId, siteId, stackId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Create Stack Loopback Interface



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
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateLoopbackInterfaceDeprecated(context.Background(), omadacId, siteId, stackId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateLoopbackInterfaceDeprecated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLoopbackInterfaceDeprecated`: OperationResponseOswLoopbackInterfaceResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateLoopbackInterfaceDeprecated`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateLoopbackInterfaceDeprecatedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswLoopbackInterfaceVO** | [**OswLoopbackInterfaceVO**](OswLoopbackInterfaceVO.md) |  | 

### Return type

[**OperationResponseOswLoopbackInterfaceResultOpenApiVO**](OperationResponseOswLoopbackInterfaceResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateOswStack

> OperationResponseWithoutResult CreateOswStack(ctx, omadacId, siteId).OswStackConfigOpenApiVO(oswStackConfigOpenApiVO).Execute()

Create switch stack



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
	oswStackConfigOpenApiVO := *openapiclient.NewOswStackConfigOpenApiVO([]openapiclient.OswStackMemberVO{*openapiclient.NewOswStackMemberVO("Mac_example", int32(123), []openapiclient.OswStackPortGroupVO{*openapiclient.NewOswStackPortGroupVO(int32(123))}, int32(123))}, "Name_example") // OswStackConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateOswStack(context.Background(), omadacId, siteId).OswStackConfigOpenApiVO(oswStackConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateOswStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOswStack`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateOswStack`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOswStackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswStackConfigOpenApiVO** | [**OswStackConfigOpenApiVO**](OswStackConfigOpenApiVO.md) |  | 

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


## CreateStackLoopbackInterface

> OperationResponseOswLoopbackInterfaceResultOpenApiVO CreateStackLoopbackInterface(ctx, omadacId, siteId, stackId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Create stack loopback interface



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
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateStackLoopbackInterface(context.Background(), omadacId, siteId, stackId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateStackLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStackLoopbackInterface`: OperationResponseOswLoopbackInterfaceResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateStackLoopbackInterface`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateStackLoopbackInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswLoopbackInterfaceVO** | [**OswLoopbackInterfaceVO**](OswLoopbackInterfaceVO.md) |  | 

### Return type

[**OperationResponseOswLoopbackInterfaceResultOpenApiVO**](OperationResponseOswLoopbackInterfaceResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateStackStaticRouting

> OperationResponseWithoutResult CreateStackStaticRouting(ctx, omadacId, siteId, stackId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Create stack staticRouting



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
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateStackStaticRouting(context.Background(), omadacId, siteId, stackId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateStackStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStackStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateStackStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateStackStaticRoutingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStaticRoutingConfigOpenApiVO** | [**OswStaticRoutingConfigOpenApiVO**](OswStaticRoutingConfigOpenApiVO.md) |  | 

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


## CreateStackStaticRoutingNew

> OperationResponseWithoutResult CreateStackStaticRoutingNew(ctx, omadacId, siteId, stackId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Create stack static routing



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
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateStackStaticRoutingNew(context.Background(), omadacId, siteId, stackId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateStackStaticRoutingNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStackStaticRoutingNew`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateStackStaticRoutingNew`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateStackStaticRoutingNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStaticRoutingConfigOpenApiVO** | [**OswStaticRoutingConfigOpenApiVO**](OswStaticRoutingConfigOpenApiVO.md) |  | 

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


## CreateStackVrf

> OperationResponseResponseIdVO CreateStackVrf(ctx, omadacId, siteId, stackId).OswVrfVO(oswVrfVO).Execute()

Create new stack vrf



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
	oswVrfVO := *openapiclient.NewOswVrfVO(false, false, "Vrf_example") // OswVrfVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.CreateStackVrf(context.Background(), omadacId, siteId, stackId).OswVrfVO(oswVrfVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.CreateStackVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStackVrf`: OperationResponseResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.CreateStackVrf`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateStackVrfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswVrfVO** | [**OswVrfVO**](OswVrfVO.md) |  | 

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


## DeleteLoopbackInterfaceDeprecated

> OperationResponseWithoutResult DeleteLoopbackInterfaceDeprecated(ctx, omadacId, siteId, stackId, loopbackInterfaceId).Execute()

Delete Stack Loopback Interface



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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteLoopbackInterfaceDeprecated(context.Background(), omadacId, siteId, stackId, loopbackInterfaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteLoopbackInterfaceDeprecated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteLoopbackInterfaceDeprecated`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteLoopbackInterfaceDeprecated`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLoopbackInterfaceDeprecatedRequest struct via the builder pattern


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


## DeleteOswStack

> OperationResponseWithoutResult DeleteOswStack(ctx, omadacId, siteId, stackId).Execute()

Delete switch stack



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteOswStack(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteOswStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOswStack`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteOswStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiDeleteOswStackRequest struct via the builder pattern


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


## DeleteStackLoopbackInterface

> OperationResponseWithoutResult DeleteStackLoopbackInterface(ctx, omadacId, siteId, stackId, loopbackInterfaceId).Execute()

Delete stack loopback interface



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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteStackLoopbackInterface(context.Background(), omadacId, siteId, stackId, loopbackInterfaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteStackLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackLoopbackInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteStackLoopbackInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackLoopbackInterfaceRequest struct via the builder pattern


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


## DeleteStackStaticRouting

> OperationResponseWithoutResult DeleteStackStaticRouting(ctx, omadacId, siteId, stackId, staticRoutingId).Execute()

Delete stack staticRouting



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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteStackStaticRouting(context.Background(), omadacId, siteId, stackId, staticRoutingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteStackStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteStackStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackStaticRoutingRequest struct via the builder pattern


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


## DeleteStackStaticRoutingNew

> OperationResponseWithoutResult DeleteStackStaticRoutingNew(ctx, omadacId, siteId, stackId, staticRoutingId).Execute()

Delete stack static routing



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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteStackStaticRoutingNew(context.Background(), omadacId, siteId, stackId, staticRoutingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteStackStaticRoutingNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackStaticRoutingNew`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteStackStaticRoutingNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackStaticRoutingNewRequest struct via the builder pattern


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


## DeleteStackVrf

> OperationResponseWithoutResult DeleteStackVrf(ctx, omadacId, siteId, stackId, vrfId).Execute()

Delete an existing stack vrf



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
	vrfId := "vrfId_example" // string | VRF ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteStackVrf(context.Background(), omadacId, siteId, stackId, vrfId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteStackVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStackVrf`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteStackVrf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**vrfId** | **string** | VRF ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStackVrfRequest struct via the builder pattern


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


## DeleteSwitchStackLagSetting

> OperationResponseWithoutResult DeleteSwitchStackLagSetting(ctx, omadacId, siteId, stackId, lagId).Execute()

Delete stack lag V2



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
	lagId := "lagId_example" // string | LAG ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteSwitchStackLagSetting(context.Background(), omadacId, siteId, stackId, lagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteSwitchStackLagSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSwitchStackLagSetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteSwitchStackLagSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSwitchStackLagSettingRequest struct via the builder pattern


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


## DeleteSwitchStackLagSettingByVersionHeader

> OperationResponseWithoutResult DeleteSwitchStackLagSettingByVersionHeader(ctx, omadacId, siteId, stackId, lagId).ApiVersion(apiVersion).Execute()

Delete stack LAG V2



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
	lagId := "lagId_example" // string | LAG ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DeleteSwitchStackLagSettingByVersionHeader(context.Background(), omadacId, siteId, stackId, lagId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DeleteSwitchStackLagSettingByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSwitchStackLagSettingByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DeleteSwitchStackLagSettingByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSwitchStackLagSettingByVersionHeaderRequest struct via the builder pattern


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


## DetectSwitchStackMembers

> OperationResponseWithoutResult DetectSwitchStackMembers(ctx, omadacId, siteId, stackId).Execute()

Detect switch stack members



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DetectSwitchStackMembers(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DetectSwitchStackMembers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DetectSwitchStackMembers`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DetectSwitchStackMembers`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiDetectSwitchStackMembersRequest struct via the builder pattern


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


## DetectSwitchStackMembersForAllStacks

> OperationResponseWithoutResult DetectSwitchStackMembersForAllStacks(ctx, omadacId, siteId).Execute()

Detect switch stacks members for all stacks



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
	resp, r, err := apiClient.StackAPI.DetectSwitchStackMembersForAllStacks(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DetectSwitchStackMembersForAllStacks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DetectSwitchStackMembersForAllStacks`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DetectSwitchStackMembersForAllStacks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDetectSwitchStackMembersForAllStacksRequest struct via the builder pattern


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


## DownloadStackDeviceInfo

> OperationResponseWithoutResult DownloadStackDeviceInfo(ctx, omadacId, siteId, stackId).Execute()

Download stack device info.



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.DownloadStackDeviceInfo(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.DownloadStackDeviceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadStackDeviceInfo`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.DownloadStackDeviceInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiDownloadStackDeviceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/octet-stream

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ForceProvisionStack

> OperationResponseWithoutResult ForceProvisionStack(ctx, omadacId, siteId, stackId).Execute()

Force provision stack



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ForceProvisionStack(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ForceProvisionStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ForceProvisionStack`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ForceProvisionStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiForceProvisionStackRequest struct via the builder pattern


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


## ForgetStack

> OperationResponseWithoutResult ForgetStack(ctx, omadacId, siteId, stackId).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()

Forget stack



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
	forgetDeviceOpenApiVO := *openapiclient.NewForgetDeviceOpenApiVO() // ForgetDeviceOpenApiVO |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ForgetStack(context.Background(), omadacId, siteId, stackId).ForgetDeviceOpenApiVO(forgetDeviceOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ForgetStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ForgetStack`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ForgetStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiForgetStackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **forgetDeviceOpenApiVO** | [**ForgetDeviceOpenApiVO**](ForgetDeviceOpenApiVO.md) |  | 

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


## GetBrief

> OperationResponseListOswInterfaceBriefVO GetBrief(ctx, omadacId, siteId, stackId).Execute()

List stack brief interfaces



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetBrief(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetBrief``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBrief`: OperationResponseListOswInterfaceBriefVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetBrief`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetBriefRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswInterfaceBriefVO**](OperationResponseListOswInterfaceBriefVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDownloadDeviceInfo

> OperationResponseWithoutResult GetDownloadDeviceInfo(ctx, omadacId, siteId, stackId).Execute()

Download stack device information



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetDownloadDeviceInfo(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetDownloadDeviceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDownloadDeviceInfo`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetDownloadDeviceInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetDownloadDeviceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/octet-stream

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridDiscoveryStackList

> OperationResponseWithoutResult GetGridDiscoveryStackList(ctx, omadacId, siteId).Execute()

Get discovery stack list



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
	resp, r, err := apiClient.StackAPI.GetGridDiscoveryStackList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridDiscoveryStackList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridDiscoveryStackList`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridDiscoveryStackList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridDiscoveryStackListRequest struct via the builder pattern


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


## GetGridOswStackList

> OperationResponseGridVOOswStackVO GetGridOswStackList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get stack list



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
	resp, r, err := apiClient.StackAPI.GetGridOswStackList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridOswStackList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridOswStackList`: OperationResponseGridVOOswStackVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridOswStackList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridOswStackListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswStackVO**](OperationResponseGridVOOswStackVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackDhcpUserList

> OperationResponseDhcpUserGridVODhcpUserVO GetGridStackDhcpUserList(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get stack dhcp user list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackDhcpUserList(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackDhcpUserList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackDhcpUserList`: OperationResponseDhcpUserGridVODhcpUserVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackDhcpUserList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackDhcpUserListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseDhcpUserGridVODhcpUserVO**](OperationResponseDhcpUserGridVODhcpUserVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackLldpNeighborTable

> OperationResponseGridVOOswLldpNeighborVO GetGridStackLldpNeighborTable(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsStandardPort(sortsStandardPort).SearchKey(searchKey).Execute()

Get stack lldp neighbor table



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
	sortsStandardPort := "sortsStandardPort_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field portId,standardPort,deviceId,systemName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackLldpNeighborTable(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsStandardPort(sortsStandardPort).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackLldpNeighborTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackLldpNeighborTable`: OperationResponseGridVOOswLldpNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackLldpNeighborTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackLldpNeighborTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsStandardPort** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchKey** | **string** | Fuzzy query parameters, support field portId,standardPort,deviceId,systemName | 

### Return type

[**OperationResponseGridVOOswLldpNeighborVO**](OperationResponseGridVOOswLldpNeighborVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackOspfNeighborTable

> OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO GetGridStackOspfNeighborTable(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()

Get stack ospf neighbor table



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
	sortsNeighborInterface := "sortsNeighborInterface_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersNeighborInterface := []string{"Inner_example"} // []string | Filter query parameters, support field neighborInterface (optional)
	filtersProcessId := "filtersProcessId_example" // string | Filter query parameters, support field processId (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field neighborIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackOspfNeighborTable(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackOspfNeighborTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackOspfNeighborTable`: OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackOspfNeighborTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackOspfNeighborTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsNeighborInterface** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersNeighborInterface** | **[]string** | Filter query parameters, support field neighborInterface | 
 **filtersProcessId** | **string** | Filter query parameters, support field processId | 
 **searchKey** | **string** | Fuzzy query parameters, support field neighborIp | 

### Return type

[**OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO**](OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackPortAndLagNetworks

> OperationResponseGridVOOswNetworkBriefInfoOpenApiVO GetGridStackPortAndLagNetworks(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get the networks used on stack's ports and lags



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackPortAndLagNetworks(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackPortAndLagNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackPortAndLagNetworks`: OperationResponseGridVOOswNetworkBriefInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackPortAndLagNetworks`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackPortAndLagNetworksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswNetworkBriefInfoOpenApiVO**](OperationResponseGridVOOswNetworkBriefInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackPortAndLagNetworksDetail

> OperationResponseGridVOOswNetworkDetailInfoOpenApiVO GetGridStackPortAndLagNetworksDetail(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get the networks detail (including the VLAN related ports and lags info) used on stack's ports and lags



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackPortAndLagNetworksDetail(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackPortAndLagNetworksDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackPortAndLagNetworksDetail`: OperationResponseGridVOOswNetworkDetailInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackPortAndLagNetworksDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackPortAndLagNetworksDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswNetworkDetailInfoOpenApiVO**](OperationResponseGridVOOswNetworkDetailInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackStaticRouting

> OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO GetGridStackStaticRouting(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get grid stack staticRouting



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackStaticRouting(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackStaticRouting`: OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackStaticRoutingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO**](OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridStackStaticRoutingNew

> OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO GetGridStackStaticRoutingNew(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get stack static routing list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetGridStackStaticRoutingNew(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetGridStackStaticRoutingNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStackStaticRoutingNew`: OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetGridStackStaticRoutingNew`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStackStaticRoutingNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO**](OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInfo

> OperationResponseListOswDDMInfoOpenApiVO GetInfo(ctx, omadacId, siteId, stackId).Execute()

Get stack DDM info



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetInfo(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInfo`: OperationResponseListOswDDMInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswDDMInfoOpenApiVO**](OperationResponseListOswDDMInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInterfaces

> OperationResponseOswInterfaceGridOswInterfaceOpenApi GetInterfaces(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

List stack interfaces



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetInterfaces(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInterfaces`: OperationResponseOswInterfaceGridOswInterfaceOpenApi
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetInterfaces`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetInterfacesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseOswInterfaceGridOswInterfaceOpenApi**](OperationResponseOswInterfaceGridOswInterfaceOpenApi.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLldpNeighbors

> OperationResponseGridVOOswLldpNeighborVO GetLldpNeighbors(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsStandardPort(sortsStandardPort).SearchKey(searchKey).Execute()

Get stack LLDP neighbor table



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
	sortsStandardPort := "sortsStandardPort_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field portId,standardPort,deviceId,systemName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetLldpNeighbors(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsStandardPort(sortsStandardPort).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetLldpNeighbors``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLldpNeighbors`: OperationResponseGridVOOswLldpNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetLldpNeighbors`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetLldpNeighborsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsStandardPort** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **searchKey** | **string** | Fuzzy query parameters, support field portId,standardPort,deviceId,systemName | 

### Return type

[**OperationResponseGridVOOswLldpNeighborVO**](OperationResponseGridVOOswLldpNeighborVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOspfNeighbors

> OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO GetOspfNeighbors(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()

Get stack OSPF neighbor table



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
	sortsNeighborInterface := "sortsNeighborInterface_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersNeighborInterface := []string{"Inner_example"} // []string | Filter query parameters, support field neighborInterface (optional)
	filtersProcessId := "filtersProcessId_example" // string | Filter query parameters, support field processId (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field neighborIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOspfNeighbors(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOspfNeighbors``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOspfNeighbors`: OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOspfNeighbors`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOspfNeighborsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsNeighborInterface** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersNeighborInterface** | **[]string** | Filter query parameters, support field neighborInterface | 
 **filtersProcessId** | **string** | Filter query parameters, support field processId | 
 **searchKey** | **string** | Fuzzy query parameters, support field neighborIp | 

### Return type

[**OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO**](OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackDDMInfo

> OperationResponseListOswDDMInfoOpenApiVO GetOswStackDDMInfo(ctx, omadacId, siteId, stackId).Execute()

Get stack ddm info.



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOswStackDDMInfo(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOswStackDDMInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackDDMInfo`: OperationResponseListOswDDMInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOswStackDDMInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswStackDDMInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswDDMInfoOpenApiVO**](OperationResponseListOswDDMInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackDetail

> OperationResponseOswStackDetailVO GetOswStackDetail(ctx, omadacId, siteId, stackId).Execute()

Get stack detail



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOswStackDetail(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOswStackDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackDetail`: OperationResponseOswStackDetailVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOswStackDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswStackDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswStackDetailVO**](OperationResponseOswStackDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackLag

> OperationResponseOswStackMemberLagVO GetOswStackLag(ctx, omadacId, siteId, stackId, lagId).Execute()

Get stack LAG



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
	lagId := "lagId_example" // string | LAG ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOswStackLag(context.Background(), omadacId, siteId, stackId, lagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOswStackLag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackLag`: OperationResponseOswStackMemberLagVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOswStackLag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswStackLagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------





### Return type

[**OperationResponseOswStackMemberLagVO**](OperationResponseOswStackMemberLagVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackLagList

> OperationResponseListOswStackMemberLagVO GetOswStackLagList(ctx, omadacId, siteId, stackId).Execute()

Get stack LAG list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOswStackLagList(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOswStackLagList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackLagList`: OperationResponseListOswStackMemberLagVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOswStackLagList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswStackLagListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswStackMemberLagVO**](OperationResponseListOswStackMemberLagVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswStackPortList

> OperationResponseListOswStackPortVO GetOswStackPortList(ctx, omadacId, siteId, stackId).Execute()

Get stack port list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetOswStackPortList(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetOswStackPortList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswStackPortList`: OperationResponseListOswStackPortVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetOswStackPortList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswStackPortListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswStackPortVO**](OperationResponseListOswStackPortVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRpvstInstancesDetail

> OperationResponseStpInstanceDetailResponseVO GetRpvstInstancesDetail(ctx, omadacId, siteId, stackId).StpInstanceDetailVO(stpInstanceDetailVO).Execute()

Get Stack StpInstanceDetail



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
	stpInstanceDetailVO := *openapiclient.NewStpInstanceDetailVO(int32(123)) // StpInstanceDetailVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetRpvstInstancesDetail(context.Background(), omadacId, siteId, stackId).StpInstanceDetailVO(stpInstanceDetailVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetRpvstInstancesDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRpvstInstancesDetail`: OperationResponseStpInstanceDetailResponseVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetRpvstInstancesDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetRpvstInstancesDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **stpInstanceDetailVO** | [**StpInstanceDetailVO**](StpInstanceDetailVO.md) |  | 

### Return type

[**OperationResponseStpInstanceDetailResponseVO**](OperationResponseStpInstanceDetailResponseVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSdmUsed

> OperationResponseOswStackSdmApplicationVO GetSdmUsed(ctx, omadacId, siteId, stackId).Execute()

Get the used sdm template num on the stack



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetSdmUsed(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetSdmUsed``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSdmUsed`: OperationResponseOswStackSdmApplicationVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetSdmUsed`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSdmUsedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswStackSdmApplicationVO**](OperationResponseOswStackSdmApplicationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackCableTestFullResults

> OperationResponseOswCableTestResultWithStatusVO GetStackCableTestFullResults(ctx, omadacId, siteId, stackId).Execute()

Get stack cable test full results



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackCableTestFullResults(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackCableTestFullResults``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackCableTestFullResults`: OperationResponseOswCableTestResultWithStatusVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackCableTestFullResults`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackCableTestFullResultsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswCableTestResultWithStatusVO**](OperationResponseOswCableTestResultWithStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackCableTestIncrementResults

> OperationResponseOswCableTestResultWithStatusVO GetStackCableTestIncrementResults(ctx, omadacId, siteId, stackId).Execute()

Get stack cable test increment results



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackCableTestIncrementResults(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackCableTestIncrementResults``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackCableTestIncrementResults`: OperationResponseOswCableTestResultWithStatusVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackCableTestIncrementResults`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackCableTestIncrementResultsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswCableTestResultWithStatusVO**](OperationResponseOswCableTestResultWithStatusVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackCableTestLogs

> OperationResponseListOswCableTestLogOpenApiVO GetStackCableTestLogs(ctx, omadacId, siteId, stackId).Execute()

Get stack cable test logs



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackCableTestLogs(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackCableTestLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackCableTestLogs`: OperationResponseListOswCableTestLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackCableTestLogs`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackCableTestLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswCableTestLogOpenApiVO**](OperationResponseListOswCableTestLogOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackCableTestPorts

> OperationResponseOswStackCableTestVO GetStackCableTestPorts(ctx, omadacId, siteId, stackId).Execute()

Get the port list of stack used for cable test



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackCableTestPorts(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackCableTestPorts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackCableTestPorts`: OperationResponseOswStackCableTestVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackCableTestPorts`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackCableTestPortsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswStackCableTestVO**](OperationResponseOswStackCableTestVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackGridVrf

> OperationResponseGridVOOswVrfOpenApiVO GetStackGridVrf(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get stack vrf page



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackGridVrf(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackGridVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackGridVrf`: OperationResponseGridVOOswVrfOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackGridVrf`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackGridVrfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswVrfOpenApiVO**](OperationResponseGridVOOswVrfOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackLagUsedFunctions

> OperationResponseListString GetStackLagUsedFunctions(ctx, omadacId, siteId, stackId, lagId).Execute()

List functions using the specified stack LAG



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
	lagId := "lagId_example" // string | LAG ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackLagUsedFunctions(context.Background(), omadacId, siteId, stackId, lagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackLagUsedFunctions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackLagUsedFunctions`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackLagUsedFunctions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStackLagUsedFunctionsRequest struct via the builder pattern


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


## GetStackNetworkList

> OperationResponseOswNetworkGridOswNetworkOpenApi GetStackNetworkList(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get stack VLAN interface list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackNetworkList(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackNetworkList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackNetworkList`: OperationResponseOswNetworkGridOswNetworkOpenApi
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackNetworkList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackNetworkListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseOswNetworkGridOswNetworkOpenApi**](OperationResponseOswNetworkGridOswNetworkOpenApi.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackPortAndLagNetwork

> OperationResponseOswPortAndLagNetworkVO GetStackPortAndLagNetwork(ctx, omadacId, siteId, stackId, networkId, vlan).Execute()

Get the stack's ports and lags that the network affects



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
	networkId := "networkId_example" // string | Network ID
	vlan := "vlan_example" // string | VLAN ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackPortAndLagNetwork(context.Background(), omadacId, siteId, stackId, networkId, vlan).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackPortAndLagNetwork``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackPortAndLagNetwork`: OperationResponseOswPortAndLagNetworkVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackPortAndLagNetwork`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**networkId** | **string** | Network ID | 
**vlan** | **string** | VLAN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStackPortAndLagNetworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------






### Return type

[**OperationResponseOswPortAndLagNetworkVO**](OperationResponseOswPortAndLagNetworkVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackRememberMe

> OperationResponseDeviceRememberConfig GetStackRememberMe(ctx, omadacId, siteId, stackId).Execute()

Get stack remember config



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackRememberMe(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackRememberMe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackRememberMe`: OperationResponseDeviceRememberConfig
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackRememberMe`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackRememberMeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseDeviceRememberConfig**](OperationResponseDeviceRememberConfig.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackRpvstInstances

> OperationResponseListOswRpvstInstanceVO GetStackRpvstInstances(ctx, omadacId, siteId, stackId).Execute()

Get Stack Rpvst Instances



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackRpvstInstances(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackRpvstInstances``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackRpvstInstances`: OperationResponseListOswRpvstInstanceVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackRpvstInstances`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackRpvstInstancesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswRpvstInstanceVO**](OperationResponseListOswRpvstInstanceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackTopology

> OperationResponseOswTopologyOpenApiVO GetStackTopology(ctx, omadacId, siteId, stackId).Execute()

Get stack topology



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackTopology(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackTopology``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackTopology`: OperationResponseOswTopologyOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackTopology`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackTopologyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswTopologyOpenApiVO**](OperationResponseOswTopologyOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackUsedSdmNum

> OperationResponseOswStackSdmApplicationVO GetStackUsedSdmNum(ctx, omadacId, siteId, stackId).Execute()

Get the used sdm template num on the stack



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackUsedSdmNum(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackUsedSdmNum``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackUsedSdmNum`: OperationResponseOswStackSdmApplicationVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackUsedSdmNum`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStackUsedSdmNumRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswStackSdmApplicationVO**](OperationResponseOswStackSdmApplicationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStackableSwitches

> OperationResponseOswStackSwitchVO GetStackableSwitches(ctx, omadacId, siteId).StackId(stackId).Execute()

Get stackable switches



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStackableSwitches(context.Background(), omadacId, siteId).StackId(stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStackableSwitches``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStackableSwitches`: OperationResponseOswStackSwitchVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStackableSwitches`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStackableSwitchesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **stackId** | **string** | Stack ID | 

### Return type

[**OperationResponseOswStackSwitchVO**](OperationResponseOswStackSwitchVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStacksRpvstInstances

> OperationResponseListOswRpvstInstanceVO GetStacksRpvstInstances(ctx, omadacId, siteId, stackId).Execute()

Get stack Rpvst Instances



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetStacksRpvstInstances(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetStacksRpvstInstances``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStacksRpvstInstances`: OperationResponseListOswRpvstInstanceVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetStacksRpvstInstances`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStacksRpvstInstancesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswRpvstInstanceVO**](OperationResponseListOswRpvstInstanceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUserList

> OperationResponseDhcpUserGridVODhcpUserVO GetUserList(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

Get stack DHCP user list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.GetUserList(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.GetUserList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUserList`: OperationResponseDhcpUserGridVODhcpUserVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.GetUserList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetUserListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseDhcpUserGridVODhcpUserVO**](OperationResponseDhcpUserGridVODhcpUserVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStackBriefInterfaces

> OperationResponseListOswInterfaceBriefVO ListStackBriefInterfaces(ctx, omadacId, siteId, stackId).Execute()

List Stack Brief Interfaces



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ListStackBriefInterfaces(context.Background(), omadacId, siteId, stackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ListStackBriefInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStackBriefInterfaces`: OperationResponseListOswInterfaceBriefVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ListStackBriefInterfaces`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListStackBriefInterfacesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswInterfaceBriefVO**](OperationResponseListOswInterfaceBriefVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStackInterfaceRuntime

> OperationResponseListOswInterfaceOpenApi ListStackInterfaceRuntime(ctx, omadacId, siteId, stackId).InterfaceRelatedIdsRequestVO(interfaceRelatedIdsRequestVO).Execute()

List stack interface runtime information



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
	interfaceRelatedIdsRequestVO := *openapiclient.NewInterfaceRelatedIdsRequestVO([]openapiclient.InterfaceRelatedIdsVO{*openapiclient.NewInterfaceRelatedIdsVO(int32(123))}) // InterfaceRelatedIdsRequestVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ListStackInterfaceRuntime(context.Background(), omadacId, siteId, stackId).InterfaceRelatedIdsRequestVO(interfaceRelatedIdsRequestVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ListStackInterfaceRuntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStackInterfaceRuntime`: OperationResponseListOswInterfaceOpenApi
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ListStackInterfaceRuntime`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListStackInterfaceRuntimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **interfaceRelatedIdsRequestVO** | [**InterfaceRelatedIdsRequestVO**](InterfaceRelatedIdsRequestVO.md) |  | 

### Return type

[**OperationResponseListOswInterfaceOpenApi**](OperationResponseListOswInterfaceOpenApi.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStackInterfaces

> OperationResponseOswInterfaceGridOswInterfaceOpenApi ListStackInterfaces(ctx, omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()

List Stack Interfaces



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ListStackInterfaces(context.Background(), omadacId, siteId, stackId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ListStackInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStackInterfaces`: OperationResponseOswInterfaceGridOswInterfaceOpenApi
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ListStackInterfaces`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListStackInterfacesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseOswInterfaceGridOswInterfaceOpenApi**](OperationResponseOswInterfaceGridOswInterfaceOpenApi.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## LocateOswStack

> OperationResponseLocateResultVO LocateOswStack(ctx, omadacId, siteId, stackId).OswStackLocateOpenApiVO(oswStackLocateOpenApiVO).Execute()

Locate switch stack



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
	oswStackLocateOpenApiVO := *openapiclient.NewOswStackLocateOpenApiVO(false) // OswStackLocateOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.LocateOswStack(context.Background(), omadacId, siteId, stackId).OswStackLocateOpenApiVO(oswStackLocateOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.LocateOswStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `LocateOswStack`: OperationResponseLocateResultVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.LocateOswStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiLocateOswStackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackLocateOpenApiVO** | [**OswStackLocateOpenApiVO**](OswStackLocateOpenApiVO.md) |  | 

### Return type

[**OperationResponseLocateResultVO**](OperationResponseLocateResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyLoopbackInterface

> OperationResponseWithoutResult ModifyLoopbackInterface(ctx, omadacId, siteId, stackId, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Modify stack loopback interface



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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyLoopbackInterface(context.Background(), omadacId, siteId, stackId, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLoopbackInterface`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyLoopbackInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLoopbackInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswLoopbackInterfaceVO** | [**OswLoopbackInterfaceVO**](OswLoopbackInterfaceVO.md) |  | 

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


## ModifyLoopbackInterfaceDeprecated

> OperationResponseWithoutResult ModifyLoopbackInterfaceDeprecated(ctx, omadacId, siteId, stackId, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Modify Stack Loopback Interface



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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyLoopbackInterfaceDeprecated(context.Background(), omadacId, siteId, stackId, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyLoopbackInterfaceDeprecated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLoopbackInterfaceDeprecated`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyLoopbackInterfaceDeprecated`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyLoopbackInterfaceDeprecatedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswLoopbackInterfaceVO** | [**OswLoopbackInterfaceVO**](OswLoopbackInterfaceVO.md) |  | 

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


## ModifyOswStack

> OperationResponseWithoutResult ModifyOswStack(ctx, omadacId, siteId, stackId).OswStackConfigOpenApiVO(oswStackConfigOpenApiVO).Execute()

Modify switch stack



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
	oswStackConfigOpenApiVO := *openapiclient.NewOswStackConfigOpenApiVO([]openapiclient.OswStackMemberVO{*openapiclient.NewOswStackMemberVO("Mac_example", int32(123), []openapiclient.OswStackPortGroupVO{*openapiclient.NewOswStackPortGroupVO(int32(123))}, int32(123))}, "Name_example") // OswStackConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyOswStack(context.Background(), omadacId, siteId, stackId).OswStackConfigOpenApiVO(oswStackConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyOswStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOswStack`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyOswStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyOswStackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackConfigOpenApiVO** | [**OswStackConfigOpenApiVO**](OswStackConfigOpenApiVO.md) |  | 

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


## ModifyOswStackDetail

> OperationResponseWithoutResult ModifyOswStackDetail(ctx, omadacId, siteId, stackId).OswStackDetailConfigOpenApiVO(oswStackDetailConfigOpenApiVO).Execute()

Modify stack detail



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
	oswStackDetailConfigOpenApiVO := *openapiclient.NewOswStackDetailConfigOpenApiVO() // OswStackDetailConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyOswStackDetail(context.Background(), omadacId, siteId, stackId).OswStackDetailConfigOpenApiVO(oswStackDetailConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyOswStackDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOswStackDetail`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyOswStackDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyOswStackDetailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackDetailConfigOpenApiVO** | [**OswStackDetailConfigOpenApiVO**](OswStackDetailConfigOpenApiVO.md) |  | 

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


## ModifyPmtudStatusDeprecated

> OperationResponseWithoutResult ModifyPmtudStatusDeprecated(ctx, omadacId, siteId, stackId).OswPmtudVO(oswPmtudVO).Execute()

Modify Stack Path MTU Discovery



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
	oswPmtudVO := *openapiclient.NewOswPmtudVO(false) // OswPmtudVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyPmtudStatusDeprecated(context.Background(), omadacId, siteId, stackId).OswPmtudVO(oswPmtudVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyPmtudStatusDeprecated``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPmtudStatusDeprecated`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyPmtudStatusDeprecated`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyPmtudStatusDeprecatedRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswPmtudVO** | [**OswPmtudVO**](OswPmtudVO.md) |  | 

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


## ModifyStackLoopbackControl

> OperationResponseWithoutResult ModifyStackLoopbackControl(ctx, omadacId, siteId, stackId).SwitchLoopbackControl(switchLoopbackControl).Execute()

Modify stack loopback control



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
	switchLoopbackControl := *openapiclient.NewSwitchLoopbackControl() // SwitchLoopbackControl | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackLoopbackControl(context.Background(), omadacId, siteId, stackId).SwitchLoopbackControl(switchLoopbackControl).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackLoopbackControl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackLoopbackControl`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackLoopbackControl`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyStackLoopbackControlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **switchLoopbackControl** | [**SwitchLoopbackControl**](SwitchLoopbackControl.md) |  | 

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


## ModifyStackNetwork

> OperationResponseOswStackNetworkModifyRespOpenApiVO ModifyStackNetwork(ctx, omadacId, siteId, stackId, networkId).OswNetworkOpenApi(oswNetworkOpenApi).Execute()

Modify stack VLAN interface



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
	networkId := "networkId_example" // string | Network ID
	oswNetworkOpenApi := *openapiclient.NewOswNetworkOpenApi("Id_example", int32(123), false, int32(123)) // OswNetworkOpenApi | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackNetwork(context.Background(), omadacId, siteId, stackId, networkId).OswNetworkOpenApi(oswNetworkOpenApi).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackNetwork``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackNetwork`: OperationResponseOswStackNetworkModifyRespOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackNetwork`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**networkId** | **string** | Network ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyStackNetworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswNetworkOpenApi** | [**OswNetworkOpenApi**](OswNetworkOpenApi.md) |  | 

### Return type

[**OperationResponseOswStackNetworkModifyRespOpenApiVO**](OperationResponseOswStackNetworkModifyRespOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyStackPmtudStatus

> OperationResponseWithoutResult ModifyStackPmtudStatus(ctx, omadacId, siteId, stackId).OswPmtudVO(oswPmtudVO).Execute()

Modify stack Path MTU discovery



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
	oswPmtudVO := *openapiclient.NewOswPmtudVO(false) // OswPmtudVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackPmtudStatus(context.Background(), omadacId, siteId, stackId).OswPmtudVO(oswPmtudVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackPmtudStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackPmtudStatus`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackPmtudStatus`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyStackPmtudStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswPmtudVO** | [**OswPmtudVO**](OswPmtudVO.md) |  | 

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


## ModifyStackRememberMe

> OperationResponseWithoutResult ModifyStackRememberMe(ctx, omadacId, siteId, stackId).DeviceRememberConfig(deviceRememberConfig).Execute()

Modify stack remember config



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
	deviceRememberConfig := *openapiclient.NewDeviceRememberConfig() // DeviceRememberConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackRememberMe(context.Background(), omadacId, siteId, stackId).DeviceRememberConfig(deviceRememberConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackRememberMe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackRememberMe`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackRememberMe`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyStackRememberMeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **deviceRememberConfig** | [**DeviceRememberConfig**](DeviceRememberConfig.md) |  | 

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


## ModifyStackStaticRouting

> OperationResponseWithoutResult ModifyStackStaticRouting(ctx, omadacId, siteId, stackId, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Modify stack staticRouting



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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackStaticRouting(context.Background(), omadacId, siteId, stackId, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyStackStaticRoutingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswStaticRoutingConfigOpenApiVO** | [**OswStaticRoutingConfigOpenApiVO**](OswStaticRoutingConfigOpenApiVO.md) |  | 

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


## ModifyStackStaticRoutingNew

> OperationResponseWithoutResult ModifyStackStaticRoutingNew(ctx, omadacId, siteId, stackId, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Modify stack static routing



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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackStaticRoutingNew(context.Background(), omadacId, siteId, stackId, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackStaticRoutingNew``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackStaticRoutingNew`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackStaticRoutingNew`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyStackStaticRoutingNewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswStaticRoutingConfigOpenApiVO** | [**OswStaticRoutingConfigOpenApiVO**](OswStaticRoutingConfigOpenApiVO.md) |  | 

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


## ModifyStackVrf

> OperationResponseWithoutResult ModifyStackVrf(ctx, omadacId, siteId, stackId, vrfId).ModifyOswVrfOpenApiVO(modifyOswVrfOpenApiVO).Execute()

Modify an existing stack vrf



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
	vrfId := "vrfId_example" // string | VRF ID
	modifyOswVrfOpenApiVO := *openapiclient.NewModifyOswVrfOpenApiVO(false) // ModifyOswVrfOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifyStackVrf(context.Background(), omadacId, siteId, stackId, vrfId).ModifyOswVrfOpenApiVO(modifyOswVrfOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifyStackVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStackVrf`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifyStackVrf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**vrfId** | **string** | VRF ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyStackVrfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **modifyOswVrfOpenApiVO** | [**ModifyOswVrfOpenApiVO**](ModifyOswVrfOpenApiVO.md) |  | 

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


## ModifySwitchStackLagSetting

> OperationResponseWithoutResult ModifySwitchStackLagSetting(ctx, omadacId, siteId, stackId, lagId).StackLagSettingVO(stackLagSettingVO).Execute()

Modify stack lag V2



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
	lagId := "lagId_example" // string | LAG ID
	stackLagSettingVO := *openapiclient.NewStackLagSettingVO() // StackLagSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifySwitchStackLagSetting(context.Background(), omadacId, siteId, stackId, lagId).StackLagSettingVO(stackLagSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifySwitchStackLagSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchStackLagSetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifySwitchStackLagSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchStackLagSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **stackLagSettingVO** | [**StackLagSettingVO**](StackLagSettingVO.md) |  | 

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


## ModifySwitchStackLagSettingByVersionHeader

> OperationResponseWithoutResult ModifySwitchStackLagSettingByVersionHeader(ctx, omadacId, siteId, stackId, lagId).ApiVersion(apiVersion).StackLagSettingVO(stackLagSettingVO).Execute()

Modify stack LAG V2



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
	lagId := "lagId_example" // string | LAG ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	stackLagSettingVO := *openapiclient.NewStackLagSettingVO() // StackLagSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifySwitchStackLagSettingByVersionHeader(context.Background(), omadacId, siteId, stackId, lagId).ApiVersion(apiVersion).StackLagSettingVO(stackLagSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifySwitchStackLagSettingByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchStackLagSettingByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifySwitchStackLagSettingByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchStackLagSettingByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **stackLagSettingVO** | [**StackLagSettingVO**](StackLagSettingVO.md) |  | 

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


## ModifySwitchStackPortSetting

> OperationResponseWithoutResult ModifySwitchStackPortSetting(ctx, omadacId, siteId, stackId, port).StackPortSettingVO(stackPortSettingVO).Execute()

Modify stack port V2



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
	port := "port_example" // string | Port ID
	stackPortSettingVO := *openapiclient.NewStackPortSettingVO() // StackPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifySwitchStackPortSetting(context.Background(), omadacId, siteId, stackId, port).StackPortSettingVO(stackPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifySwitchStackPortSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchStackPortSetting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifySwitchStackPortSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchStackPortSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **stackPortSettingVO** | [**StackPortSettingVO**](StackPortSettingVO.md) |  | 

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


## ModifySwitchStackPortSettingByVersionHeader

> OperationResponseWithoutResult ModifySwitchStackPortSettingByVersionHeader(ctx, omadacId, siteId, stackId, port).ApiVersion(apiVersion).StackPortSettingVO(stackPortSettingVO).Execute()

Modify stack port V2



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
	port := "port_example" // string | Port ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.
	stackPortSettingVO := *openapiclient.NewStackPortSettingVO() // StackPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.ModifySwitchStackPortSettingByVersionHeader(context.Background(), omadacId, siteId, stackId, port).ApiVersion(apiVersion).StackPortSettingVO(stackPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.ModifySwitchStackPortSettingByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchStackPortSettingByVersionHeader`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.ModifySwitchStackPortSettingByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**stackId** | **string** | Stack ID | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchStackPortSettingByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **stackPortSettingVO** | [**StackPortSettingVO**](StackPortSettingVO.md) |  | 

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


## RebootOswStack

> OperationResponseListRebootResultVO RebootOswStack(ctx, omadacId, siteId, stackId).OswStackRebootOpenApiVO(oswStackRebootOpenApiVO).Execute()

Reboot switch stack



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
	oswStackRebootOpenApiVO := *openapiclient.NewOswStackRebootOpenApiVO() // OswStackRebootOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.RebootOswStack(context.Background(), omadacId, siteId, stackId).OswStackRebootOpenApiVO(oswStackRebootOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.RebootOswStack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RebootOswStack`: OperationResponseListRebootResultVO
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.RebootOswStack`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiRebootOswStackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswStackRebootOpenApiVO** | [**OswStackRebootOpenApiVO**](OswStackRebootOpenApiVO.md) |  | 

### Return type

[**OperationResponseListRebootResultVO**](OperationResponseListRebootResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StartStackCableTest

> OperationResponseWithoutResult StartStackCableTest(ctx, omadacId, siteId, stackId).OswCableTestTestingPortOpenApiVO(oswCableTestTestingPortOpenApiVO).Execute()

Start stack cable test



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
	oswCableTestTestingPortOpenApiVO := *openapiclient.NewOswCableTestTestingPortOpenApiVO() // OswCableTestTestingPortOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StackAPI.StartStackCableTest(context.Background(), omadacId, siteId, stackId).OswCableTestTestingPortOpenApiVO(oswCableTestTestingPortOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StackAPI.StartStackCableTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartStackCableTest`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `StackAPI.StartStackCableTest`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiStartStackCableTestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswCableTestTestingPortOpenApiVO** | [**OswCableTestTestingPortOpenApiVO**](OswCableTestTestingPortOpenApiVO.md) |  | 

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

