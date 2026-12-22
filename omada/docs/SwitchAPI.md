# SwitchAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddPortTag**](SwitchAPI.md#addporttag) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/port-tag | Create new switch port label
[**BatchApplySwitchNetwork**](SwitchAPI.md#batchapplyswitchnetwork) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/networks | Batch modify switch VLAN interfaces
[**BatchModifyESLoopbackControl**](SwitchAPI.md#batchmodifyesloopbackcontrol) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/cmd/switches/es/config/loopback | Batch modify switch loopback control (Agile series)
[**BatchModifyLoopbackControl**](SwitchAPI.md#batchmodifyloopbackcontrol) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/cmd/switches/config/loopback | Batch modify switch loopback control
[**BatchModifySwitchPort**](SwitchAPI.md#batchmodifyswitchport) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/config | Batch modify switch port
[**BatchModifySwitchesPortLag**](SwitchAPI.md#batchmodifyswitchesportlag) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/multi-ports/config | Batch modify switches ports and lags
[**BatchPortPoERecovery**](SwitchAPI.md#batchportpoerecovery) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/poe-recovery | Switch port PoE recovery
[**BatchSetNameForGivenPorts1**](SwitchAPI.md#batchsetnameforgivenports1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/name | Batch set name for given ports
[**BatchSetPoeModeForGivenPorts1**](SwitchAPI.md#batchsetpoemodeforgivenports1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/poe-mode | Batch set PoE mode for given ports
[**BatchSetPortStatusForGivenPorts1**](SwitchAPI.md#batchsetportstatusforgivenports1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/status | Batch set status for given ports
[**BatchSetProfileOverrideForGivenPorts1**](SwitchAPI.md#batchsetprofileoverrideforgivenports1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/multi-ports/profile-override | Batch set profile-override for given ports
[**CancelCableTest**](SwitchAPI.md#cancelcabletest) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/cancel | Cancel cable test
[**ClearOswPortCounters**](SwitchAPI.md#clearoswportcounters) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/multi-ports/clear-counters | Clear the switches ports counters
[**CreateLoopbackInterface**](SwitchAPI.md#createloopbackinterface) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/loopback-interface | Create loopback interface
[**CreateOswVrf**](SwitchAPI.md#createoswvrf) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/vrfs | Create new vrf
[**CreateStaticRouting**](SwitchAPI.md#createstaticrouting) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/staticRoutings | Create switch staticRouting
[**CreateSwitchStaticRouting**](SwitchAPI.md#createswitchstaticrouting) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/static-routings | Create switch staticRouting
[**DeleteLoopbackInterface**](SwitchAPI.md#deleteloopbackinterface) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/loopback-interface/{loopbackInterfaceId} | Delete loopback interface
[**DeleteOswVrf**](SwitchAPI.md#deleteoswvrf) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/vrfs/{vrfId} | Delete vrf
[**DeletePortTag**](SwitchAPI.md#deleteporttag) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/port-tag | Delete an existing switch port label
[**DeleteStaticRouting**](SwitchAPI.md#deletestaticrouting) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/staticRoutings/{staticRoutingId} | Delete switch staticRouting
[**DeleteSwitchLag**](SwitchAPI.md#deleteswitchlag) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/lags/{lagId} | Delete switch LAG
[**DeleteSwitchPortTag**](SwitchAPI.md#deleteswitchporttag) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/port-tag/{tagId} | Delete an existing switch port label
[**DeleteSwitchStaticRouting**](SwitchAPI.md#deleteswitchstaticrouting) | **Delete** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/static-routings/{staticRoutingId} | Delete switch staticRouting
[**GetBatchRpvstInstancesByVersionHeader**](SwitchAPI.md#getbatchrpvstinstancesbyversionheader) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/rpvst-instances | Query batch Rpvst Instances V2
[**GetBatchSelectOswDetailsView**](SwitchAPI.md#getbatchselectoswdetailsview) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/ports/select | Query the switches and ports detail in batches
[**GetBatchSwitchExistNetworks**](SwitchAPI.md#getbatchswitchexistnetworks) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/exist-network | Query the networks intersections existing on multiple switches
[**GetCableTestFullResults**](SwitchAPI.md#getcabletestfullresults) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/full-results | Get the cable test full results
[**GetCableTestIncrementResults**](SwitchAPI.md#getcabletestincrementresults) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/increment-results | Get the cable test increment results
[**GetCableTestLogs**](SwitchAPI.md#getcabletestlogs) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/logs | Get the cable test logs
[**GetCableTestOswPorts**](SwitchAPI.md#getcabletestoswports) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/ports | Get the port list used for cable test
[**GetESGeneralConfig**](SwitchAPI.md#getesgeneralconfig) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/es/{switchMac}/general-config | Get switch general config (Agile series )
[**GetESInfo**](SwitchAPI.md#getesinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/es/{switchMac} | Get switch info (Agile series)
[**GetESNetworkOverview**](SwitchAPI.md#getesnetworkoverview) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/es/{switchMac}/network-overview | Query Agile series switch valid network
[**GetGeneralConfig**](SwitchAPI.md#getgeneralconfig) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/general-config | Get switch general config
[**GetGridDhcpUserList**](SwitchAPI.md#getgriddhcpuserlist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/dhcp/user-list | Get switch DHCP user list
[**GetGridLldpNeighborTable**](SwitchAPI.md#getgridlldpneighbortable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/lldp-neighbors | Get switch LLDP neighbor table
[**GetGridOspfNeighborTable**](SwitchAPI.md#getgridospfneighbortable) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ospf-neighbors | Get switch OSPF neighbor table
[**GetGridPortAndLagNetworks1**](SwitchAPI.md#getgridportandlagnetworks1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/port-lag-networks | Get the networks used on switch&#39;s ports and lags
[**GetGridPortAndLagNetworksDetail**](SwitchAPI.md#getgridportandlagnetworksdetail) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/networks-detail | Get the networks detail (including the VLAN related ports and lags info) used on switch&#39;s ports and lags
[**GetGridStaticRouting**](SwitchAPI.md#getgridstaticrouting) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/staticRoutings | Get grid switch staticRouting
[**GetGridSwitchStaticRouting**](SwitchAPI.md#getgridswitchstaticrouting) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/static-routings | Get grid switch staticRouting
[**GetGridSwitchesPortsCounters**](SwitchAPI.md#getgridswitchesportscounters) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/ports/counters | Get the switches ports counters information
[**GetGridSwitchesPortsOverview**](SwitchAPI.md#getgridswitchesportsoverview) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/ports/overview | Get the switches ports overview
[**GetGridSwitchesPortsPoe**](SwitchAPI.md#getgridswitchesportspoe) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/ports/poe-info | Get the switches ports PoE information
[**GetGridVrf**](SwitchAPI.md#getgridvrf) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/vrfs | Get the vrfs on the switch
[**GetL3SwitchUsedSdmNum**](SwitchAPI.md#getl3switchusedsdmnum) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/l3-sdm-used | Get the used sdm template num on the campus series switches
[**GetOswDDMInfo**](SwitchAPI.md#getoswddminfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ddm/info | Get OSW DDM info
[**GetOswDetailInfoListForPortsView**](SwitchAPI.md#getoswdetailinfolistforportsview) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/ports/switch-detail | Get the switches detail for ports view
[**GetOswForGivenLanNetworkIdAndVlan**](SwitchAPI.md#getoswforgivenlannetworkidandvlan) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/networks/{networkId}/vlans/{vlan}/switches | Get the paging query for the osws with given network ID and VLAN
[**GetOswsDetails**](SwitchAPI.md#getoswsdetails) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/details | Query the details of osws with given omadacid, siteid and MACs and stackIds
[**GetOswsSupportArpDetect**](SwitchAPI.md#getoswssupportarpdetect) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/supportArpDetect | Get the paging query for the osws that support arp detect.
[**GetOswsSupportDhcpSnoop**](SwitchAPI.md#getoswssupportdhcpsnoop) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/supportDhcpSnoop | Get the paging query for the osws that support dhcp snoop.
[**GetPortAndLagNetwork1**](SwitchAPI.md#getportandlagnetwork1) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/port-lag-networks/{networkId}/vlan/{vlan} | Get the switch&#39;s ports and lags that the network affects
[**GetPortTags**](SwitchAPI.md#getporttags) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/port-tag | Get switch port label list
[**GetRpvstInstances**](SwitchAPI.md#getrpvstinstances) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/rpvst-instances | Get Rpvst Instances
[**GetStpInstancesDetail**](SwitchAPI.md#getstpinstancesdetail) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/stp/instance-detail | Query StpInstanceDetail
[**GetSupportArpDetect**](SwitchAPI.md#getsupportarpdetect) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/support-arp-detect | Get the paging query for the osws that support ARP detect
[**GetSupportDhcpSnoop**](SwitchAPI.md#getsupportdhcpsnoop) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/support-dhcp-snoop | Get the paging query for the osws that support DHCP snoop
[**GetSwitchExistNetworks**](SwitchAPI.md#getswitchexistnetworks) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/exist-network | Get the networks existing on the switch
[**GetSwitchInfo**](SwitchAPI.md#getswitchinfo) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac} | Get switch info
[**GetSwitchLagUsedFunctions**](SwitchAPI.md#getswitchlagusedfunctions) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/lags/{lagId}/used-functions | List functions using the specified LAG
[**GetSwitchUsedSdmNum**](SwitchAPI.md#getswitchusedsdmnum) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/sdm-used | Get the used sdm template num on the switch
[**ListSwitchBriefInterfaces**](SwitchAPI.md#listswitchbriefinterfaces) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/interfaces/brief | List switch brief interfaces
[**ListSwitchInterfaceRuntime**](SwitchAPI.md#listswitchinterfaceruntime) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/interfaces/runtime | List switch interface runtime information
[**ListSwitchInterfaces**](SwitchAPI.md#listswitchinterfaces) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/interfaces | List switch interfaces
[**ListSwitchNetworks**](SwitchAPI.md#listswitchnetworks) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/networks | Query switch VLAN interface infos
[**ModfiyLoopbackInterface**](SwitchAPI.md#modfiyloopbackinterface) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/loopback-interface/{loopbackInterfaceId} | Modify loopback interface
[**ModifyESGeneralConfig**](SwitchAPI.md#modifyesgeneralconfig) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/es/{switchMac}/general-config | Modify switch general config (Agile series)
[**ModifyESLoopbackControl**](SwitchAPI.md#modifyesloopbackcontrol) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/es/{switchMac}/config/loopback | Modify switch loopback control (Agile series)
[**ModifyGeneralConfig**](SwitchAPI.md#modifygeneralconfig) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/general-config | Modify switch general config
[**ModifyLoopbackControl**](SwitchAPI.md#modifyloopbackcontrol) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/config/loopback | Modify switch loopback control
[**ModifyOswVrf**](SwitchAPI.md#modifyoswvrf) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/vrfs/{vrfId} | Modify vrf
[**ModifyPmtudStatus1**](SwitchAPI.md#modifypmtudstatus1) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/interfaces/pmtud | Modify Path MTU discovery
[**ModifyPortTag**](SwitchAPI.md#modifyporttag) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/port-tag | Modify an existing switch port label
[**ModifyStaticRouting**](SwitchAPI.md#modifystaticrouting) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/staticRoutings/{staticRoutingId} | Modify switch staticRouting
[**ModifySwitchLag**](SwitchAPI.md#modifyswitchlag) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/lags/{lagId} | Modify switch LAG
[**ModifySwitchNetwork**](SwitchAPI.md#modifyswitchnetwork) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/networks/{networkId} | Modify switch network config
[**ModifySwitchPort**](SwitchAPI.md#modifyswitchport) | **Patch** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port} | Modify switch port
[**ModifySwitchStaticRouting**](SwitchAPI.md#modifyswitchstaticrouting) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/static-routings/{staticRoutingId} | Modify switch staticRouting
[**SetNameForGivenPort1**](SwitchAPI.md#setnameforgivenport1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/name | Set name for given port
[**SetPoeModeForGivenPort1**](SwitchAPI.md#setpoemodeforgivenport1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/poe-mode | Set PoE mode for given port
[**SetPortModeForGivenPort1**](SwitchAPI.md#setportmodeforgivenport1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/status | Set port status for given port
[**SetProfileForGivenPort1**](SwitchAPI.md#setprofileforgivenport1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/profile | Set profile for given port
[**SetProfileForGivenPortV2**](SwitchAPI.md#setprofileforgivenportv2) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/profiles | Set profile for given port
[**SetProfileOverrideForGivenPort1**](SwitchAPI.md#setprofileoverrideforgivenport1) | **Put** /openapi/v1/{omadacId}/sites/{siteId}/switches/{switchMac}/ports/{port}/profile-override | Set profile-override for given port
[**StartCableTest**](SwitchAPI.md#startcabletest) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/cable-test/switches/{switchMac}/start | Start cable test



## AddPortTag

> OperationResponseCreatePortTagResVO AddPortTag(ctx, omadacId, siteId).CreatePortTagOpenApiVO(createPortTagOpenApiVO).Execute()

Create new switch port label



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	createPortTagOpenApiVO := *openapiclient.NewCreatePortTagOpenApiVO("Name_example") // CreatePortTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.AddPortTag(context.Background(), omadacId, siteId).CreatePortTagOpenApiVO(createPortTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.AddPortTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddPortTag`: OperationResponseCreatePortTagResVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.AddPortTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddPortTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **createPortTagOpenApiVO** | [**CreatePortTagOpenApiVO**](CreatePortTagOpenApiVO.md) |  | 

### Return type

[**OperationResponseCreatePortTagResVO**](OperationResponseCreatePortTagResVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchApplySwitchNetwork

> OperationResponseWithoutResult BatchApplySwitchNetwork(ctx, omadacId, siteId, switchMac).BatchApplyOswNetworkOpenApi(batchApplyOswNetworkOpenApi).Execute()

Batch modify switch VLAN interfaces



### Example

```go
package main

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
	batchApplyOswNetworkOpenApi := *openapiclient.NewBatchApplyOswNetworkOpenApi([]openapiclient.OswNetworkBaseOpenApi{*openapiclient.NewOswNetworkBaseOpenApi("Id_example", int32(123))}) // BatchApplyOswNetworkOpenApi | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchApplySwitchNetwork(context.Background(), omadacId, siteId, switchMac).BatchApplyOswNetworkOpenApi(batchApplyOswNetworkOpenApi).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchApplySwitchNetwork``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchApplySwitchNetwork`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchApplySwitchNetwork`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchApplySwitchNetworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchApplyOswNetworkOpenApi** | [**BatchApplyOswNetworkOpenApi**](BatchApplyOswNetworkOpenApi.md) |  | 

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


## BatchModifyESLoopbackControl

> OperationResponseWithoutResult BatchModifyESLoopbackControl(ctx, omadacId, siteId).EasyManagedSwitchBatchLoopbackControl(easyManagedSwitchBatchLoopbackControl).Execute()

Batch modify switch loopback control (Agile series)



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	easyManagedSwitchBatchLoopbackControl := *openapiclient.NewEasyManagedSwitchBatchLoopbackControl([]string{"SwitchMacList_example"}) // EasyManagedSwitchBatchLoopbackControl | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchModifyESLoopbackControl(context.Background(), omadacId, siteId).EasyManagedSwitchBatchLoopbackControl(easyManagedSwitchBatchLoopbackControl).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchModifyESLoopbackControl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyESLoopbackControl`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchModifyESLoopbackControl`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifyESLoopbackControlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **easyManagedSwitchBatchLoopbackControl** | [**EasyManagedSwitchBatchLoopbackControl**](EasyManagedSwitchBatchLoopbackControl.md) |  | 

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


## BatchModifyLoopbackControl

> OperationResponseWithoutResult BatchModifyLoopbackControl(ctx, omadacId, siteId).SwitchBatchLoopbackControl(switchBatchLoopbackControl).Execute()

Batch modify switch loopback control



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	switchBatchLoopbackControl := *openapiclient.NewSwitchBatchLoopbackControl([]string{"SwitchMacList_example"}) // SwitchBatchLoopbackControl | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchModifyLoopbackControl(context.Background(), omadacId, siteId).SwitchBatchLoopbackControl(switchBatchLoopbackControl).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchModifyLoopbackControl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifyLoopbackControl`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchModifyLoopbackControl`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifyLoopbackControlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **switchBatchLoopbackControl** | [**SwitchBatchLoopbackControl**](SwitchBatchLoopbackControl.md) |  | 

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


## BatchModifySwitchPort

> OperationResponseString BatchModifySwitchPort(ctx, omadacId, siteId, switchMac).BatchOswPortSettingVO(batchOswPortSettingVO).Execute()

Batch modify switch port



### Example

```go
package main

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
	batchOswPortSettingVO := *openapiclient.NewBatchOswPortSettingVO([]int32{int32(123)}) // BatchOswPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchModifySwitchPort(context.Background(), omadacId, siteId, switchMac).BatchOswPortSettingVO(batchOswPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchModifySwitchPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifySwitchPort`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchModifySwitchPort`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchModifySwitchPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchOswPortSettingVO** | [**BatchOswPortSettingVO**](BatchOswPortSettingVO.md) |  | 

### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchModifySwitchesPortLag

> OperationResponseString BatchModifySwitchesPortLag(ctx, omadacId, siteId).MultiOswPortSettingOpenApiVO(multiOswPortSettingOpenApiVO).Execute()

Batch modify switches ports and lags



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	multiOswPortSettingOpenApiVO := *openapiclient.NewMultiOswPortSettingOpenApiVO(false, []openapiclient.OswPortLagListVO{*openapiclient.NewOswPortLagListVO("Mac_example")}) // MultiOswPortSettingOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchModifySwitchesPortLag(context.Background(), omadacId, siteId).MultiOswPortSettingOpenApiVO(multiOswPortSettingOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchModifySwitchesPortLag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchModifySwitchesPortLag`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchModifySwitchesPortLag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchModifySwitchesPortLagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **multiOswPortSettingOpenApiVO** | [**MultiOswPortSettingOpenApiVO**](MultiOswPortSettingOpenApiVO.md) |  | 

### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchPortPoERecovery

> OperationResponseOswPoeResultOpenApiVO BatchPortPoERecovery(ctx, omadacId, siteId, switchMac).OswPoeRecoverOpenApiVO(oswPoeRecoverOpenApiVO).Execute()

Switch port PoE recovery



### Example

```go
package main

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
	oswPoeRecoverOpenApiVO := *openapiclient.NewOswPoeRecoverOpenApiVO([]int32{int32(123)}) // OswPoeRecoverOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchPortPoERecovery(context.Background(), omadacId, siteId, switchMac).OswPoeRecoverOpenApiVO(oswPoeRecoverOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchPortPoERecovery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchPortPoERecovery`: OperationResponseOswPoeResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchPortPoERecovery`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchPortPoERecoveryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswPoeRecoverOpenApiVO** | [**OswPoeRecoverOpenApiVO**](OswPoeRecoverOpenApiVO.md) |  | 

### Return type

[**OperationResponseOswPoeResultOpenApiVO**](OperationResponseOswPoeResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchSetNameForGivenPorts1

> OperationResponseWithoutResult BatchSetNameForGivenPorts1(ctx, omadacId, siteId, switchMac).PortNameList(portNameList).Execute()

Batch set name for given ports



### Example

```go
package main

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
	portNameList := *openapiclient.NewPortNameList([]openapiclient.SwitchMultiPortName{*openapiclient.NewSwitchMultiPortName("Name_example", int32(123))}) // PortNameList | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchSetNameForGivenPorts1(context.Background(), omadacId, siteId, switchMac).PortNameList(portNameList).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchSetNameForGivenPorts1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchSetNameForGivenPorts1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchSetNameForGivenPorts1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchSetNameForGivenPorts1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **portNameList** | [**PortNameList**](PortNameList.md) |  | 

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


## BatchSetPoeModeForGivenPorts1

> OperationResponseWithoutResult BatchSetPoeModeForGivenPorts1(ctx, omadacId, siteId, switchMac).SwitchPortsPoe(switchPortsPoe).Execute()

Batch set PoE mode for given ports



### Example

```go
package main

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
	switchPortsPoe := *openapiclient.NewSwitchPortsPoe(int32(123), []int32{int32(123)}) // SwitchPortsPoe | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchSetPoeModeForGivenPorts1(context.Background(), omadacId, siteId, switchMac).SwitchPortsPoe(switchPortsPoe).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchSetPoeModeForGivenPorts1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchSetPoeModeForGivenPorts1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchSetPoeModeForGivenPorts1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchSetPoeModeForGivenPorts1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **switchPortsPoe** | [**SwitchPortsPoe**](SwitchPortsPoe.md) |  | 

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


## BatchSetPortStatusForGivenPorts1

> OperationResponseWithoutResult BatchSetPortStatusForGivenPorts1(ctx, omadacId, siteId, switchMac).SwitchPortsStatus(switchPortsStatus).Execute()

Batch set status for given ports



### Example

```go
package main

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
	switchPortsStatus := *openapiclient.NewSwitchPortsStatus([]int32{int32(123)}, int32(123)) // SwitchPortsStatus | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchSetPortStatusForGivenPorts1(context.Background(), omadacId, siteId, switchMac).SwitchPortsStatus(switchPortsStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchSetPortStatusForGivenPorts1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchSetPortStatusForGivenPorts1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchSetPortStatusForGivenPorts1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchSetPortStatusForGivenPorts1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **switchPortsStatus** | [**SwitchPortsStatus**](SwitchPortsStatus.md) |  | 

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


## BatchSetProfileOverrideForGivenPorts1

> OperationResponseWithoutResult BatchSetProfileOverrideForGivenPorts1(ctx, omadacId, siteId, switchMac).BatchProfileOverride(batchProfileOverride).Execute()

Batch set profile-override for given ports



### Example

```go
package main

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
	batchProfileOverride := *openapiclient.NewBatchProfileOverride([]int32{int32(123)}, false) // BatchProfileOverride | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.BatchSetProfileOverrideForGivenPorts1(context.Background(), omadacId, siteId, switchMac).BatchProfileOverride(batchProfileOverride).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.BatchSetProfileOverrideForGivenPorts1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchSetProfileOverrideForGivenPorts1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.BatchSetProfileOverrideForGivenPorts1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiBatchSetProfileOverrideForGivenPorts1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **batchProfileOverride** | [**BatchProfileOverride**](BatchProfileOverride.md) |  | 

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


## CancelCableTest

> OperationResponseWithoutResult CancelCableTest(ctx, omadacId, siteId, switchMac).Execute()

Cancel cable test



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.CancelCableTest(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.CancelCableTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelCableTest`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.CancelCableTest`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCancelCableTestRequest struct via the builder pattern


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


## ClearOswPortCounters

> OperationResponseString ClearOswPortCounters(ctx, omadacId, siteId).ClearCountersVO(clearCountersVO).Execute()

Clear the switches ports counters



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	clearCountersVO := *openapiclient.NewClearCountersVO([]openapiclient.PortParamVO{*openapiclient.NewPortParamVO(int32(123), "SwitchMac_example")}) // ClearCountersVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ClearOswPortCounters(context.Background(), omadacId, siteId).ClearCountersVO(clearCountersVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ClearOswPortCounters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClearOswPortCounters`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ClearOswPortCounters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiClearOswPortCountersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **clearCountersVO** | [**ClearCountersVO**](ClearCountersVO.md) |  | 

### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateLoopbackInterface

> OperationResponseOswLoopbackInterfaceResultOpenApiVO CreateLoopbackInterface(ctx, omadacId, siteId, switchMac).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Create loopback interface



### Example

```go
package main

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
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.CreateLoopbackInterface(context.Background(), omadacId, siteId, switchMac).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.CreateLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLoopbackInterface`: OperationResponseOswLoopbackInterfaceResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.CreateLoopbackInterface`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateLoopbackInterfaceRequest struct via the builder pattern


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


## CreateOswVrf

> OperationResponseResponseIdVO CreateOswVrf(ctx, omadacId, siteId, switchMac).OswVrfConfigOpenApiVO(oswVrfConfigOpenApiVO).Execute()

Create new vrf



### Example

```go
package main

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
	oswVrfConfigOpenApiVO := *openapiclient.NewOswVrfConfigOpenApiVO(false) // OswVrfConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.CreateOswVrf(context.Background(), omadacId, siteId, switchMac).OswVrfConfigOpenApiVO(oswVrfConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.CreateOswVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOswVrf`: OperationResponseResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.CreateOswVrf`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateOswVrfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswVrfConfigOpenApiVO** | [**OswVrfConfigOpenApiVO**](OswVrfConfigOpenApiVO.md) |  | 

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


## CreateStaticRouting

> OperationResponseWithoutResult CreateStaticRouting(ctx, omadacId, siteId, switchMac).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Create switch staticRouting



### Example

```go
package main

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
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.CreateStaticRouting(context.Background(), omadacId, siteId, switchMac).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.CreateStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.CreateStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateStaticRoutingRequest struct via the builder pattern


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


## CreateSwitchStaticRouting

> OperationResponseWithoutResult CreateSwitchStaticRouting(ctx, omadacId, siteId, switchMac).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Create switch staticRouting



### Example

```go
package main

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
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.CreateSwitchStaticRouting(context.Background(), omadacId, siteId, switchMac).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.CreateSwitchStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSwitchStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.CreateSwitchStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiCreateSwitchStaticRoutingRequest struct via the builder pattern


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


## DeleteLoopbackInterface

> OperationResponse DeleteLoopbackInterface(ctx, omadacId, siteId, switchMac, loopbackInterfaceId).Execute()

Delete loopback interface



### Example

```go
package main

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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteLoopbackInterface(context.Background(), omadacId, siteId, switchMac, loopbackInterfaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteLoopbackInterface`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteLoopbackInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLoopbackInterfaceRequest struct via the builder pattern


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


## DeleteOswVrf

> OperationResponseWithoutResult DeleteOswVrf(ctx, omadacId, siteId, switchMac, vrfId).Execute()

Delete vrf



### Example

```go
package main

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
	vrfId := "vrfId_example" // string | VRF ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteOswVrf(context.Background(), omadacId, siteId, switchMac, vrfId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteOswVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOswVrf`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteOswVrf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**vrfId** | **string** | VRF ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOswVrfRequest struct via the builder pattern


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


## DeletePortTag

> OperationResponseWithoutResult DeletePortTag(ctx, omadacId, siteId).DeletePortTagOpenApiVO(deletePortTagOpenApiVO).Execute()

Delete an existing switch port label



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	deletePortTagOpenApiVO := *openapiclient.NewDeletePortTagOpenApiVO("TagId_example") // DeletePortTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeletePortTag(context.Background(), omadacId, siteId).DeletePortTagOpenApiVO(deletePortTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeletePortTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePortTag`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeletePortTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePortTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **deletePortTagOpenApiVO** | [**DeletePortTagOpenApiVO**](DeletePortTagOpenApiVO.md) |  | 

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


## DeleteStaticRouting

> OperationResponseWithoutResult DeleteStaticRouting(ctx, omadacId, siteId, switchMac, staticRoutingId).Execute()

Delete switch staticRouting



### Example

```go
package main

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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteStaticRouting(context.Background(), omadacId, siteId, switchMac, staticRoutingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStaticRoutingRequest struct via the builder pattern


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


## DeleteSwitchLag

> OperationResponseString DeleteSwitchLag(ctx, omadacId, siteId, switchMac, lagId).Execute()

Delete switch LAG



### Example

```go
package main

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
	lagId := "lagId_example" // string | LAG ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteSwitchLag(context.Background(), omadacId, siteId, switchMac, lagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteSwitchLag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSwitchLag`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteSwitchLag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSwitchLagRequest struct via the builder pattern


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


## DeleteSwitchPortTag

> OperationResponseWithoutResult DeleteSwitchPortTag(ctx, omadacId, siteId, tagId).Execute()

Delete an existing switch port label



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	tagId := "tagId_example" // string | Tag ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteSwitchPortTag(context.Background(), omadacId, siteId, tagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteSwitchPortTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSwitchPortTag`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteSwitchPortTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**tagId** | **string** | Tag ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSwitchPortTagRequest struct via the builder pattern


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


## DeleteSwitchStaticRouting

> OperationResponseWithoutResult DeleteSwitchStaticRouting(ctx, omadacId, siteId, switchMac, staticRoutingId).Execute()

Delete switch staticRouting



### Example

```go
package main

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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.DeleteSwitchStaticRouting(context.Background(), omadacId, siteId, switchMac, staticRoutingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.DeleteSwitchStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSwitchStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.DeleteSwitchStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSwitchStaticRoutingRequest struct via the builder pattern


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


## GetBatchRpvstInstancesByVersionHeader

> OperationResponseListOswRpvstInstanceVO GetBatchRpvstInstancesByVersionHeader(ctx, omadacId, siteId).ApiVersion(apiVersion).OswMacListVO(oswMacListVO).Execute()

Query batch Rpvst Instances V2



### Example

```go
package main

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
	oswMacListVO := *openapiclient.NewOswMacListVO([]string{"SwitchMacList_example"}) // OswMacListVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetBatchRpvstInstancesByVersionHeader(context.Background(), omadacId, siteId).ApiVersion(apiVersion).OswMacListVO(oswMacListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetBatchRpvstInstancesByVersionHeader``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchRpvstInstancesByVersionHeader`: OperationResponseListOswRpvstInstanceVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetBatchRpvstInstancesByVersionHeader`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchRpvstInstancesByVersionHeaderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 
 **oswMacListVO** | [**OswMacListVO**](OswMacListVO.md) |  | 

### Return type

[**OperationResponseListOswRpvstInstanceVO**](OperationResponseListOswRpvstInstanceVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchSelectOswDetailsView

> OperationResponseListOswDetailBatchSelectedVO GetBatchSelectOswDetailsView(ctx, omadacId, siteId).MultiOswPortSelectVO(multiOswPortSelectVO).Execute()

Query the switches and ports detail in batches



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	multiOswPortSelectVO := *openapiclient.NewMultiOswPortSelectVO(false, []openapiclient.OswPortLagListVO{*openapiclient.NewOswPortLagListVO("Mac_example")}) // MultiOswPortSelectVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetBatchSelectOswDetailsView(context.Background(), omadacId, siteId).MultiOswPortSelectVO(multiOswPortSelectVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetBatchSelectOswDetailsView``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchSelectOswDetailsView`: OperationResponseListOswDetailBatchSelectedVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetBatchSelectOswDetailsView`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchSelectOswDetailsViewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **multiOswPortSelectVO** | [**MultiOswPortSelectVO**](MultiOswPortSelectVO.md) |  | 

### Return type

[**OperationResponseListOswDetailBatchSelectedVO**](OperationResponseListOswDetailBatchSelectedVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBatchSwitchExistNetworks

> OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO GetBatchSwitchExistNetworks(ctx, omadacId, siteId).OswMacListVO(oswMacListVO).Execute()

Query the networks intersections existing on multiple switches



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetBatchSwitchExistNetworks(context.Background(), omadacId, siteId).OswMacListVO(oswMacListVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetBatchSwitchExistNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBatchSwitchExistNetworks`: OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetBatchSwitchExistNetworks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBatchSwitchExistNetworksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswMacListVO** | [**OswMacListVO**](OswMacListVO.md) |  | 

### Return type

[**OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO**](OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCableTestFullResults

> OperationResponseOswCableTestResultWithStatusVO GetCableTestFullResults(ctx, omadacId, siteId, switchMac).Execute()

Get the cable test full results



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetCableTestFullResults(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetCableTestFullResults``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestFullResults`: OperationResponseOswCableTestResultWithStatusVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetCableTestFullResults`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetCableTestFullResultsRequest struct via the builder pattern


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


## GetCableTestIncrementResults

> OperationResponseOswCableTestResultWithStatusVO GetCableTestIncrementResults(ctx, omadacId, siteId, switchMac).Execute()

Get the cable test increment results



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetCableTestIncrementResults(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetCableTestIncrementResults``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestIncrementResults`: OperationResponseOswCableTestResultWithStatusVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetCableTestIncrementResults`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetCableTestIncrementResultsRequest struct via the builder pattern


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


## GetCableTestLogs

> OperationResponseListOswCableTestLogOpenApiVO GetCableTestLogs(ctx, omadacId, siteId, switchMac).Execute()

Get the cable test logs



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetCableTestLogs(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetCableTestLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestLogs`: OperationResponseListOswCableTestLogOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetCableTestLogs`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetCableTestLogsRequest struct via the builder pattern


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


## GetCableTestOswPorts

> OperationResponseListOswCableTestPortVO GetCableTestOswPorts(ctx, omadacId, siteId, switchMac).Execute()

Get the port list used for cable test



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetCableTestOswPorts(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetCableTestOswPorts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCableTestOswPorts`: OperationResponseListOswCableTestPortVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetCableTestOswPorts`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetCableTestOswPortsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListOswCableTestPortVO**](OperationResponseListOswCableTestPortVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetESGeneralConfig

> OperationResponseEasyManagedSwitchGeneralConfigDetail GetESGeneralConfig(ctx, omadacId, siteId, switchMac).Execute()

Get switch general config (Agile series )



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetESGeneralConfig(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetESGeneralConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetESGeneralConfig`: OperationResponseEasyManagedSwitchGeneralConfigDetail
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetESGeneralConfig`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetESGeneralConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseEasyManagedSwitchGeneralConfigDetail**](OperationResponseEasyManagedSwitchGeneralConfigDetail.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetESInfo

> OperationResponseEasyManageOverviewInfo GetESInfo(ctx, omadacId, siteId, switchMac).Execute()

Get switch info (Agile series)



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetESInfo(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetESInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetESInfo`: OperationResponseEasyManageOverviewInfo
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetESInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetESInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseEasyManageOverviewInfo**](OperationResponseEasyManageOverviewInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetESNetworkOverview

> OperationResponseListNetworkPortsAssociationVO GetESNetworkOverview(ctx, omadacId, siteId, switchMac).Execute()

Query Agile series switch valid network



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetESNetworkOverview(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetESNetworkOverview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetESNetworkOverview`: OperationResponseListNetworkPortsAssociationVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetESNetworkOverview`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetESNetworkOverviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseListNetworkPortsAssociationVO**](OperationResponseListNetworkPortsAssociationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGeneralConfig

> OperationResponseSwitchGeneralConfig GetGeneralConfig(ctx, omadacId, siteId, switchMac).Execute()

Get switch general config



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGeneralConfig(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGeneralConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGeneralConfig`: OperationResponseSwitchGeneralConfig
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGeneralConfig`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGeneralConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseSwitchGeneralConfig**](OperationResponseSwitchGeneralConfig.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridDhcpUserList

> OperationResponseDhcpUserGridVODhcpUserVO GetGridDhcpUserList(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get switch DHCP user list



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridDhcpUserList(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridDhcpUserList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridDhcpUserList`: OperationResponseDhcpUserGridVODhcpUserVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridDhcpUserList`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridDhcpUserListRequest struct via the builder pattern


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


## GetGridLldpNeighborTable

> OperationResponseGridVOOswLldpNeighborVO GetGridLldpNeighborTable(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsPortId(sortsPortId).SearchKey(searchKey).Execute()

Get switch LLDP neighbor table



### Example

```go
package main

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
	sortsPortId := "sortsPortId_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field portId,standardPort,deviceId,systemName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridLldpNeighborTable(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsPortId(sortsPortId).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridLldpNeighborTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridLldpNeighborTable`: OperationResponseGridVOOswLldpNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridLldpNeighborTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridLldpNeighborTableRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]
 **sortsPortId** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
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


## GetGridOspfNeighborTable

> OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO GetGridOspfNeighborTable(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()

Get switch OSPF neighbor table



### Example

```go
package main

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
	sortsNeighborInterface := "sortsNeighborInterface_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersNeighborInterface := []string{"Inner_example"} // []string | Filter query parameters, support field neighborInterface (optional)
	filtersProcessId := "filtersProcessId_example" // string | Filter query parameters, support field processId (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field neighborIp (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridOspfNeighborTable(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).SortsNeighborInterface(sortsNeighborInterface).FiltersNeighborInterface(filtersNeighborInterface).FiltersProcessId(filtersProcessId).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridOspfNeighborTable``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridOspfNeighborTable`: OperationResponseOswOspfNeighborGridVOOswOspfNeighborVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridOspfNeighborTable`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridOspfNeighborTableRequest struct via the builder pattern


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


## GetGridPortAndLagNetworks1

> OperationResponseGridVOOswNetworkBriefInfoOpenApiVO GetGridPortAndLagNetworks1(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get the networks used on switch's ports and lags



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridPortAndLagNetworks1(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridPortAndLagNetworks1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridPortAndLagNetworks1`: OperationResponseGridVOOswNetworkBriefInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridPortAndLagNetworks1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridPortAndLagNetworks1Request struct via the builder pattern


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


## GetGridPortAndLagNetworksDetail

> OperationResponseGridVOOswNetworkDetailInfoOpenApiVO GetGridPortAndLagNetworksDetail(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get the networks detail (including the VLAN related ports and lags info) used on switch's ports and lags



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridPortAndLagNetworksDetail(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridPortAndLagNetworksDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridPortAndLagNetworksDetail`: OperationResponseGridVOOswNetworkDetailInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridPortAndLagNetworksDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridPortAndLagNetworksDetailRequest struct via the builder pattern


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


## GetGridStaticRouting

> OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO GetGridStaticRouting(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get grid switch staticRouting



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridStaticRouting(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridStaticRouting`: OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridStaticRoutingRequest struct via the builder pattern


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


## GetGridSwitchStaticRouting

> OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO GetGridSwitchStaticRouting(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get grid switch staticRouting



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridSwitchStaticRouting(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridSwitchStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridSwitchStaticRouting`: OperationResponseOswStaticRoutingGridVOOswStaticRoutingVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridSwitchStaticRouting`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridSwitchStaticRoutingRequest struct via the builder pattern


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


## GetGridSwitchesPortsCounters

> OperationResponseGridVOOswPortsSettingCountersVO GetGridSwitchesPortsCounters(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the switches ports counters information



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetGridSwitchesPortsCounters(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridSwitchesPortsCounters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridSwitchesPortsCounters`: OperationResponseGridVOOswPortsSettingCountersVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridSwitchesPortsCounters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridSwitchesPortsCountersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswPortsSettingCountersVO**](OperationResponseGridVOOswPortsSettingCountersVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridSwitchesPortsOverview

> OperationResponseGridVOOswPortsSettingOverviewVO GetGridSwitchesPortsOverview(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the switches ports overview



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetGridSwitchesPortsOverview(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridSwitchesPortsOverview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridSwitchesPortsOverview`: OperationResponseGridVOOswPortsSettingOverviewVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridSwitchesPortsOverview`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridSwitchesPortsOverviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswPortsSettingOverviewVO**](OperationResponseGridVOOswPortsSettingOverviewVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridSwitchesPortsPoe

> OperationResponseGridVOOswPortsSettingPoeVO GetGridSwitchesPortsPoe(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the switches ports PoE information



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetGridSwitchesPortsPoe(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridSwitchesPortsPoe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridSwitchesPortsPoe`: OperationResponseGridVOOswPortsSettingPoeVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridSwitchesPortsPoe`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetGridSwitchesPortsPoeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswPortsSettingPoeVO**](OperationResponseGridVOOswPortsSettingPoeVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGridVrf

> OperationResponseGridVOOswVrfOpenApiVO GetGridVrf(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Get the vrfs on the switch



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetGridVrf(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetGridVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGridVrf`: OperationResponseGridVOOswVrfOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetGridVrf`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetGridVrfRequest struct via the builder pattern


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


## GetL3SwitchUsedSdmNum

> OperationResponseOswL3SdmApplicationVO GetL3SwitchUsedSdmNum(ctx, omadacId, siteId, switchMac).Execute()

Get the used sdm template num on the campus series switches



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetL3SwitchUsedSdmNum(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetL3SwitchUsedSdmNum``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetL3SwitchUsedSdmNum`: OperationResponseOswL3SdmApplicationVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetL3SwitchUsedSdmNum`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetL3SwitchUsedSdmNumRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswL3SdmApplicationVO**](OperationResponseOswL3SdmApplicationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswDDMInfo

> OperationResponseListOswDDMInfoOpenApiVO GetOswDDMInfo(ctx, omadacId, siteId, switchMac).Execute()

Get OSW DDM info



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetOswDDMInfo(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswDDMInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswDDMInfo`: OperationResponseListOswDDMInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswDDMInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswDDMInfoRequest struct via the builder pattern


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


## GetOswDetailInfoListForPortsView

> OperationResponseListOswDetailForPortsViewVO GetOswDetailInfoListForPortsView(ctx, omadacId, siteId).Execute()

Get the switches detail for ports view



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetOswDetailInfoListForPortsView(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswDetailInfoListForPortsView``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswDetailInfoListForPortsView`: OperationResponseListOswDetailForPortsViewVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswDetailInfoListForPortsView`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswDetailInfoListForPortsViewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListOswDetailForPortsViewVO**](OperationResponseListOswDetailForPortsViewVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswForGivenLanNetworkIdAndVlan

> OperationResponseGridVOOswDataVO GetOswForGivenLanNetworkIdAndVlan(ctx, omadacId, siteId, networkId, vlan).Page(page).PageSize(pageSize).Execute()

Get the paging query for the osws with given network ID and VLAN



### Example

```go
package main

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
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetOswForGivenLanNetworkIdAndVlan(context.Background(), omadacId, siteId, networkId, vlan).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswForGivenLanNetworkIdAndVlan``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswForGivenLanNetworkIdAndVlan`: OperationResponseGridVOOswDataVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswForGivenLanNetworkIdAndVlan`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetOswForGivenLanNetworkIdAndVlanRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswDataVO**](OperationResponseGridVOOswDataVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswsDetails

> OperationResponseListOswDataVO GetOswsDetails(ctx, omadacId, siteId).OswDetailOpenApiVO(oswDetailOpenApiVO).Execute()

Query the details of osws with given omadacid, siteid and MACs and stackIds



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	oswDetailOpenApiVO := *openapiclient.NewOswDetailOpenApiVO("NetworkId_example", int32(123)) // OswDetailOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetOswsDetails(context.Background(), omadacId, siteId).OswDetailOpenApiVO(oswDetailOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswsDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswsDetails`: OperationResponseListOswDataVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswsDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswsDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **oswDetailOpenApiVO** | [**OswDetailOpenApiVO**](OswDetailOpenApiVO.md) |  | 

### Return type

[**OperationResponseListOswDataVO**](OperationResponseListOswDataVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOswsSupportArpDetect

> OperationResponse GetOswsSupportArpDetect(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the paging query for the osws that support arp detect.



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetOswsSupportArpDetect(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswsSupportArpDetect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswsSupportArpDetect`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswsSupportArpDetect`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswsSupportArpDetectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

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


## GetOswsSupportDhcpSnoop

> OperationResponse GetOswsSupportDhcpSnoop(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the paging query for the osws that support dhcp snoop.



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetOswsSupportDhcpSnoop(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetOswsSupportDhcpSnoop``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOswsSupportDhcpSnoop`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetOswsSupportDhcpSnoop`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOswsSupportDhcpSnoopRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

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


## GetPortAndLagNetwork1

> OperationResponseOswPortAndLagNetworkVO GetPortAndLagNetwork1(ctx, omadacId, siteId, switchMac, networkId, vlan).Execute()

Get the switch's ports and lags that the network affects



### Example

```go
package main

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
	networkId := "networkId_example" // string | Network ID
	vlan := "vlan_example" // string | VLAN ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetPortAndLagNetwork1(context.Background(), omadacId, siteId, switchMac, networkId, vlan).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetPortAndLagNetwork1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortAndLagNetwork1`: OperationResponseOswPortAndLagNetworkVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetPortAndLagNetwork1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**networkId** | **string** | Network ID | 
**vlan** | **string** | VLAN ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortAndLagNetwork1Request struct via the builder pattern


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


## GetPortTags

> OperationResponseListPortTagOpenApiVO GetPortTags(ctx, omadacId, siteId).Execute()

Get switch port label list



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetPortTags(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetPortTags``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPortTags`: OperationResponseListPortTagOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetPortTags`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPortTagsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseListPortTagOpenApiVO**](OperationResponseListPortTagOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRpvstInstances

> OperationResponseListOswRpvstInstanceVO GetRpvstInstances(ctx, omadacId, siteId, switchMac).Execute()

Get Rpvst Instances



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetRpvstInstances(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetRpvstInstances``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRpvstInstances`: OperationResponseListOswRpvstInstanceVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetRpvstInstances`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetRpvstInstancesRequest struct via the builder pattern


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


## GetStpInstancesDetail

> OperationResponseStpInstanceDetailResponseVO GetStpInstancesDetail(ctx, omadacId, siteId, switchMac).StpInstanceDetailVO(stpInstanceDetailVO).Execute()

Query StpInstanceDetail



### Example

```go
package main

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
	stpInstanceDetailVO := *openapiclient.NewStpInstanceDetailVO(int32(123)) // StpInstanceDetailVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetStpInstancesDetail(context.Background(), omadacId, siteId, switchMac).StpInstanceDetailVO(stpInstanceDetailVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetStpInstancesDetail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStpInstancesDetail`: OperationResponseStpInstanceDetailResponseVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetStpInstancesDetail`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetStpInstancesDetailRequest struct via the builder pattern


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


## GetSupportArpDetect

> OperationResponseGridVOOswDataVO GetSupportArpDetect(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the paging query for the osws that support ARP detect



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetSupportArpDetect(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSupportArpDetect``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSupportArpDetect`: OperationResponseGridVOOswDataVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSupportArpDetect`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSupportArpDetectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswDataVO**](OperationResponseGridVOOswDataVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSupportDhcpSnoop

> OperationResponseGridVOOswDataVO GetSupportDhcpSnoop(ctx, omadacId, siteId).Page(page).PageSize(pageSize).Execute()

Get the paging query for the osws that support DHCP snoop



### Example

```go
package main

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
	resp, r, err := apiClient.SwitchAPI.GetSupportDhcpSnoop(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSupportDhcpSnoop``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSupportDhcpSnoop`: OperationResponseGridVOOswDataVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSupportDhcpSnoop`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSupportDhcpSnoopRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–1000. Defaults to 20. | [default to 20]

### Return type

[**OperationResponseGridVOOswDataVO**](OperationResponseGridVOOswDataVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchExistNetworks

> OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO GetSwitchExistNetworks(ctx, omadacId, siteId, switchMac).Execute()

Get the networks existing on the switch



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetSwitchExistNetworks(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSwitchExistNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchExistNetworks`: OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSwitchExistNetworks`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSwitchExistNetworksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO**](OperationResponseOpenApiListVOLanNetworkSplitOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchInfo

> OperationResponseSwitchOverviewInfo GetSwitchInfo(ctx, omadacId, siteId, switchMac).Execute()

Get switch info



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetSwitchInfo(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSwitchInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchInfo`: OperationResponseSwitchOverviewInfo
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSwitchInfo`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSwitchInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseSwitchOverviewInfo**](OperationResponseSwitchOverviewInfo.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSwitchLagUsedFunctions

> OperationResponseListString GetSwitchLagUsedFunctions(ctx, omadacId, siteId, switchMac, lagId).Execute()

List functions using the specified LAG



### Example

```go
package main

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
	lagId := "lagId_example" // string | LAG ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetSwitchLagUsedFunctions(context.Background(), omadacId, siteId, switchMac, lagId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSwitchLagUsedFunctions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchLagUsedFunctions`: OperationResponseListString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSwitchLagUsedFunctions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSwitchLagUsedFunctionsRequest struct via the builder pattern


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


## GetSwitchUsedSdmNum

> OperationResponseOswSdmApplicationVO GetSwitchUsedSdmNum(ctx, omadacId, siteId, switchMac).Execute()

Get the used sdm template num on the switch



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.GetSwitchUsedSdmNum(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.GetSwitchUsedSdmNum``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSwitchUsedSdmNum`: OperationResponseOswSdmApplicationVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.GetSwitchUsedSdmNum`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiGetSwitchUsedSdmNumRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**OperationResponseOswSdmApplicationVO**](OperationResponseOswSdmApplicationVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSwitchBriefInterfaces

> OperationResponseListOswInterfaceBriefVO ListSwitchBriefInterfaces(ctx, omadacId, siteId, switchMac).Execute()

List switch brief interfaces



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ListSwitchBriefInterfaces(context.Background(), omadacId, siteId, switchMac).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ListSwitchBriefInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSwitchBriefInterfaces`: OperationResponseListOswInterfaceBriefVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ListSwitchBriefInterfaces`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListSwitchBriefInterfacesRequest struct via the builder pattern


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


## ListSwitchInterfaceRuntime

> OperationResponseListOswInterfaceOpenApi ListSwitchInterfaceRuntime(ctx, omadacId, siteId, switchMac).InterfaceRelatedIdsRequestVO(interfaceRelatedIdsRequestVO).Execute()

List switch interface runtime information



### Example

```go
package main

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
	interfaceRelatedIdsRequestVO := *openapiclient.NewInterfaceRelatedIdsRequestVO([]openapiclient.InterfaceRelatedIdsVO{*openapiclient.NewInterfaceRelatedIdsVO(int32(123))}) // InterfaceRelatedIdsRequestVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ListSwitchInterfaceRuntime(context.Background(), omadacId, siteId, switchMac).InterfaceRelatedIdsRequestVO(interfaceRelatedIdsRequestVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ListSwitchInterfaceRuntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSwitchInterfaceRuntime`: OperationResponseListOswInterfaceOpenApi
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ListSwitchInterfaceRuntime`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListSwitchInterfaceRuntimeRequest struct via the builder pattern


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


## ListSwitchInterfaces

> OperationResponseOswInterfaceGridOswInterfaceOpenApi ListSwitchInterfaces(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

List switch interfaces



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ListSwitchInterfaces(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ListSwitchInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSwitchInterfaces`: OperationResponseOswInterfaceGridOswInterfaceOpenApi
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ListSwitchInterfaces`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListSwitchInterfacesRequest struct via the builder pattern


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


## ListSwitchNetworks

> OperationResponseOswNetworkGridOswNetworkOpenApi ListSwitchNetworks(ctx, omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()

Query switch VLAN interface infos



### Example

```go
package main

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ListSwitchNetworks(context.Background(), omadacId, siteId, switchMac).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ListSwitchNetworks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSwitchNetworks`: OperationResponseOswNetworkGridOswNetworkOpenApi
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ListSwitchNetworks`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiListSwitchNetworksRequest struct via the builder pattern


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


## ModfiyLoopbackInterface

> OperationResponse ModfiyLoopbackInterface(ctx, omadacId, siteId, switchMac, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()

Modify loopback interface



### Example

```go
package main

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
	loopbackInterfaceId := "loopbackInterfaceId_example" // string | Loopback Interface ID
	oswLoopbackInterfaceVO := *openapiclient.NewOswLoopbackInterfaceVO("Ip_example", int32(123), "Name_example", int32(123)) // OswLoopbackInterfaceVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModfiyLoopbackInterface(context.Background(), omadacId, siteId, switchMac, loopbackInterfaceId).OswLoopbackInterfaceVO(oswLoopbackInterfaceVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModfiyLoopbackInterface``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModfiyLoopbackInterface`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModfiyLoopbackInterface`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**loopbackInterfaceId** | **string** | Loopback Interface ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModfiyLoopbackInterfaceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswLoopbackInterfaceVO** | [**OswLoopbackInterfaceVO**](OswLoopbackInterfaceVO.md) |  | 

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


## ModifyESGeneralConfig

> OperationResponseESDetailVO ModifyESGeneralConfig(ctx, omadacId, siteId, switchMac).EasyManagedSwitchGeneralConfig(easyManagedSwitchGeneralConfig).Execute()

Modify switch general config (Agile series)



### Example

```go
package main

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
	easyManagedSwitchGeneralConfig := *openapiclient.NewEasyManagedSwitchGeneralConfig() // EasyManagedSwitchGeneralConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyESGeneralConfig(context.Background(), omadacId, siteId, switchMac).EasyManagedSwitchGeneralConfig(easyManagedSwitchGeneralConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyESGeneralConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyESGeneralConfig`: OperationResponseESDetailVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyESGeneralConfig`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyESGeneralConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **easyManagedSwitchGeneralConfig** | [**EasyManagedSwitchGeneralConfig**](EasyManagedSwitchGeneralConfig.md) |  | 

### Return type

[**OperationResponseESDetailVO**](OperationResponseESDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyESLoopbackControl

> OperationResponseWithoutResult ModifyESLoopbackControl(ctx, omadacId, siteId, switchMac).EasyManagedSwitchLoopbackControl(easyManagedSwitchLoopbackControl).Execute()

Modify switch loopback control (Agile series)



### Example

```go
package main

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
	easyManagedSwitchLoopbackControl := *openapiclient.NewEasyManagedSwitchLoopbackControl() // EasyManagedSwitchLoopbackControl | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyESLoopbackControl(context.Background(), omadacId, siteId, switchMac).EasyManagedSwitchLoopbackControl(easyManagedSwitchLoopbackControl).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyESLoopbackControl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyESLoopbackControl`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyESLoopbackControl`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyESLoopbackControlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **easyManagedSwitchLoopbackControl** | [**EasyManagedSwitchLoopbackControl**](EasyManagedSwitchLoopbackControl.md) |  | 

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


## ModifyGeneralConfig

> OperationResponseOswDetailVO ModifyGeneralConfig(ctx, omadacId, siteId, switchMac).SwitchGeneralConfig(switchGeneralConfig).Execute()

Modify switch general config



### Example

```go
package main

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
	switchGeneralConfig := *openapiclient.NewSwitchGeneralConfig() // SwitchGeneralConfig | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyGeneralConfig(context.Background(), omadacId, siteId, switchMac).SwitchGeneralConfig(switchGeneralConfig).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyGeneralConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyGeneralConfig`: OperationResponseOswDetailVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyGeneralConfig`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyGeneralConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **switchGeneralConfig** | [**SwitchGeneralConfig**](SwitchGeneralConfig.md) |  | 

### Return type

[**OperationResponseOswDetailVO**](OperationResponseOswDetailVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifyLoopbackControl

> OperationResponseWithoutResult ModifyLoopbackControl(ctx, omadacId, siteId, switchMac).SwitchLoopbackControl(switchLoopbackControl).Execute()

Modify switch loopback control



### Example

```go
package main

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
	switchLoopbackControl := *openapiclient.NewSwitchLoopbackControl() // SwitchLoopbackControl | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyLoopbackControl(context.Background(), omadacId, siteId, switchMac).SwitchLoopbackControl(switchLoopbackControl).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyLoopbackControl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyLoopbackControl`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyLoopbackControl`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyLoopbackControlRequest struct via the builder pattern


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


## ModifyOswVrf

> OperationResponseWithoutResult ModifyOswVrf(ctx, omadacId, siteId, switchMac, vrfId).OswVrfConfigOpenApiVO(oswVrfConfigOpenApiVO).Execute()

Modify vrf



### Example

```go
package main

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
	vrfId := "vrfId_example" // string | VRF ID
	oswVrfConfigOpenApiVO := *openapiclient.NewOswVrfConfigOpenApiVO(false) // OswVrfConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyOswVrf(context.Background(), omadacId, siteId, switchMac, vrfId).OswVrfConfigOpenApiVO(oswVrfConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyOswVrf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyOswVrf`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyOswVrf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**vrfId** | **string** | VRF ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyOswVrfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswVrfConfigOpenApiVO** | [**OswVrfConfigOpenApiVO**](OswVrfConfigOpenApiVO.md) |  | 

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


## ModifyPmtudStatus1

> OperationResponse ModifyPmtudStatus1(ctx, omadacId, siteId, switchMac).OswPmtudVO(oswPmtudVO).Execute()

Modify Path MTU discovery



### Example

```go
package main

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
	oswPmtudVO := *openapiclient.NewOswPmtudVO(false) // OswPmtudVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyPmtudStatus1(context.Background(), omadacId, siteId, switchMac).OswPmtudVO(oswPmtudVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyPmtudStatus1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPmtudStatus1`: OperationResponse
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyPmtudStatus1`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiModifyPmtudStatus1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **oswPmtudVO** | [**OswPmtudVO**](OswPmtudVO.md) |  | 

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


## ModifyPortTag

> OperationResponseWithoutResult ModifyPortTag(ctx, omadacId, siteId).PortTagOpenApiVO(portTagOpenApiVO).Execute()

Modify an existing switch port label



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	portTagOpenApiVO := *openapiclient.NewPortTagOpenApiVO("Name_example", "TagId_example") // PortTagOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyPortTag(context.Background(), omadacId, siteId).PortTagOpenApiVO(portTagOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyPortTag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyPortTag`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyPortTag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyPortTagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **portTagOpenApiVO** | [**PortTagOpenApiVO**](PortTagOpenApiVO.md) |  | 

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


## ModifyStaticRouting

> OperationResponseWithoutResult ModifyStaticRouting(ctx, omadacId, siteId, switchMac, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Modify switch staticRouting



### Example

```go
package main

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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifyStaticRouting(context.Background(), omadacId, siteId, switchMac, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifyStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifyStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifyStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifyStaticRoutingRequest struct via the builder pattern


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


## ModifySwitchLag

> OperationResponseString ModifySwitchLag(ctx, omadacId, siteId, switchMac, lagId).OswLagSettingVO(oswLagSettingVO).Execute()

Modify switch LAG



### Example

```go
package main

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
	lagId := "lagId_example" // string | LAG ID
	oswLagSettingVO := *openapiclient.NewOswLagSettingVO() // OswLagSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifySwitchLag(context.Background(), omadacId, siteId, switchMac, lagId).OswLagSettingVO(oswLagSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifySwitchLag``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchLag`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifySwitchLag`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**lagId** | **string** | LAG ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchLagRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswLagSettingVO** | [**OswLagSettingVO**](OswLagSettingVO.md) |  | 

### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifySwitchNetwork

> OperationResponseResponseIdVO ModifySwitchNetwork(ctx, omadacId, siteId, switchMac, networkId).OswNetworkOpenApi(oswNetworkOpenApi).Execute()

Modify switch network config



### Example

```go
package main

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
	networkId := "networkId_example" // string | Network ID
	oswNetworkOpenApi := *openapiclient.NewOswNetworkOpenApi("Id_example", int32(123), false, int32(123)) // OswNetworkOpenApi | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifySwitchNetwork(context.Background(), omadacId, siteId, switchMac, networkId).OswNetworkOpenApi(oswNetworkOpenApi).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifySwitchNetwork``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchNetwork`: OperationResponseResponseIdVO
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifySwitchNetwork`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**networkId** | **string** | Network ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchNetworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswNetworkOpenApi** | [**OswNetworkOpenApi**](OswNetworkOpenApi.md) |  | 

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


## ModifySwitchPort

> OperationResponseString ModifySwitchPort(ctx, omadacId, siteId, switchMac, port).OswPortSettingVO(oswPortSettingVO).Execute()

Modify switch port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	oswPortSettingVO := *openapiclient.NewOswPortSettingVO() // OswPortSettingVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifySwitchPort(context.Background(), omadacId, siteId, switchMac, port).OswPortSettingVO(oswPortSettingVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifySwitchPort``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchPort`: OperationResponseString
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifySwitchPort`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchPortRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **oswPortSettingVO** | [**OswPortSettingVO**](OswPortSettingVO.md) |  | 

### Return type

[**OperationResponseString**](OperationResponseString.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ModifySwitchStaticRouting

> OperationResponseWithoutResult ModifySwitchStaticRouting(ctx, omadacId, siteId, switchMac, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()

Modify switch staticRouting



### Example

```go
package main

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
	staticRoutingId := "staticRoutingId_example" // string | Static routing ID
	oswStaticRoutingConfigOpenApiVO := *openapiclient.NewOswStaticRoutingConfigOpenApiVO([]string{"Destinations_example"}, int32(123), int32(123), "NextHopIp_example", false) // OswStaticRoutingConfigOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.ModifySwitchStaticRouting(context.Background(), omadacId, siteId, switchMac, staticRoutingId).OswStaticRoutingConfigOpenApiVO(oswStaticRoutingConfigOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.ModifySwitchStaticRouting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ModifySwitchStaticRouting`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.ModifySwitchStaticRouting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**staticRoutingId** | **string** | Static routing ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiModifySwitchStaticRoutingRequest struct via the builder pattern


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


## SetNameForGivenPort1

> OperationResponseWithoutResult SetNameForGivenPort1(ctx, omadacId, siteId, switchMac, port).SwitchPortName(switchPortName).Execute()

Set name for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	switchPortName := *openapiclient.NewSwitchPortName("Name_example") // SwitchPortName | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetNameForGivenPort1(context.Background(), omadacId, siteId, switchMac, port).SwitchPortName(switchPortName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetNameForGivenPort1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetNameForGivenPort1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetNameForGivenPort1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetNameForGivenPort1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **switchPortName** | [**SwitchPortName**](SwitchPortName.md) |  | 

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


## SetPoeModeForGivenPort1

> OperationResponseWithoutResult SetPoeModeForGivenPort1(ctx, omadacId, siteId, switchMac, port).SwitchPortPoe(switchPortPoe).Execute()

Set PoE mode for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	switchPortPoe := *openapiclient.NewSwitchPortPoe(int32(123)) // SwitchPortPoe | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetPoeModeForGivenPort1(context.Background(), omadacId, siteId, switchMac, port).SwitchPortPoe(switchPortPoe).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetPoeModeForGivenPort1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetPoeModeForGivenPort1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetPoeModeForGivenPort1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetPoeModeForGivenPort1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **switchPortPoe** | [**SwitchPortPoe**](SwitchPortPoe.md) |  | 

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


## SetPortModeForGivenPort1

> OperationResponseWithoutResult SetPortModeForGivenPort1(ctx, omadacId, siteId, switchMac, port).SwitchPortStatus(switchPortStatus).Execute()

Set port status for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	switchPortStatus := *openapiclient.NewSwitchPortStatus(int32(123)) // SwitchPortStatus | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetPortModeForGivenPort1(context.Background(), omadacId, siteId, switchMac, port).SwitchPortStatus(switchPortStatus).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetPortModeForGivenPort1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetPortModeForGivenPort1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetPortModeForGivenPort1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetPortModeForGivenPort1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **switchPortStatus** | [**SwitchPortStatus**](SwitchPortStatus.md) |  | 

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


## SetProfileForGivenPort1

> OperationResponseWithoutResult SetProfileForGivenPort1(ctx, omadacId, siteId, switchMac, port).SwitchProfileID(switchProfileID).Execute()

Set profile for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	switchProfileID := *openapiclient.NewSwitchProfileID("ProfileId_example") // SwitchProfileID | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetProfileForGivenPort1(context.Background(), omadacId, siteId, switchMac, port).SwitchProfileID(switchProfileID).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetProfileForGivenPort1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetProfileForGivenPort1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetProfileForGivenPort1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetProfileForGivenPort1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **switchProfileID** | [**SwitchProfileID**](SwitchProfileID.md) |  | 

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


## SetProfileForGivenPortV2

> OperationResponseWithoutResult SetProfileForGivenPortV2(ctx, omadacId, siteId, switchMac, port).SwitchProfileID(switchProfileID).Execute()

Set profile for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	switchProfileID := *openapiclient.NewSwitchProfileID("ProfileId_example") // SwitchProfileID | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetProfileForGivenPortV2(context.Background(), omadacId, siteId, switchMac, port).SwitchProfileID(switchProfileID).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetProfileForGivenPortV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetProfileForGivenPortV2`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetProfileForGivenPortV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetProfileForGivenPortV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **switchProfileID** | [**SwitchProfileID**](SwitchProfileID.md) |  | 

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


## SetProfileOverrideForGivenPort1

> OperationResponseWithoutResult SetProfileOverrideForGivenPort1(ctx, omadacId, siteId, switchMac, port).ProfileOverride(profileOverride).Execute()

Set profile-override for given port



### Example

```go
package main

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
	port := "port_example" // string | Port ID
	profileOverride := *openapiclient.NewProfileOverride(false) // ProfileOverride | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.SetProfileOverrideForGivenPort1(context.Background(), omadacId, siteId, switchMac, port).ProfileOverride(profileOverride).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.SetProfileOverrideForGivenPort1``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetProfileOverrideForGivenPort1`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.SetProfileOverrideForGivenPort1`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 
**switchMac** | **string** | Switch MAC address, like AA-BB-CC-DD-EE-FF | 
**port** | **string** | Port ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetProfileOverrideForGivenPort1Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **profileOverride** | [**ProfileOverride**](ProfileOverride.md) |  | 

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


## StartCableTest

> OperationResponseWithoutResult StartCableTest(ctx, omadacId, siteId, switchMac).OswCableTestTestingPortOpenApiVO(oswCableTestTestingPortOpenApiVO).Execute()

Start cable test



### Example

```go
package main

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
	oswCableTestTestingPortOpenApiVO := *openapiclient.NewOswCableTestTestingPortOpenApiVO() // OswCableTestTestingPortOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SwitchAPI.StartCableTest(context.Background(), omadacId, siteId, switchMac).OswCableTestTestingPortOpenApiVO(oswCableTestTestingPortOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SwitchAPI.StartCableTest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StartCableTest`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `SwitchAPI.StartCableTest`: %v\n", resp)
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

Other parameters are passed through a pointer to a apiStartCableTestRequest struct via the builder pattern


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

