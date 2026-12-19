# GatewayPortSettingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BandCtrl** | Pointer to [**OsgPortBandCtrlOpenApiVO**](OsgPortBandCtrlOpenApiVO.md) | Speed Limit | [optional] 
**BandWidthCtrlType** | Pointer to **int32** | Bandwidth control type should be a value as follows: 0: Off; 1: Rate Limit; 2: Storm Control. | [optional] 
**DslSettings** | Pointer to [**DslSettings**](DslSettings.md) | DSL port configurations. | [optional] 
**Duplex** | Pointer to **int32** | Port duplex mode should be a value as follows: 0: Auto; 1: Half; 2: Full | [optional] 
**FlowControl** | Pointer to **bool** | Enable flow control or not.(When the port supports flow control.) | [optional] 
**LinkSpeed** | Pointer to **int32** | Port link speed should be a value as follows: 0: Auto; 1: 10M; 2: 100M; 3: 1000M; 4: 2500M; 5: 10G; 6: 5G | [optional] 
**LoopbackControl** | Pointer to **int32** | Port loopback control setting. | [optional] 
**MirrorEnable** | Pointer to **bool** | Port enabled mirror or not | [optional] 
**MirrorMode** | Pointer to **int32** | Port mirror mode should be a value as follow: 0: ingress; 1: egress; 2: ingress and egress. | [optional] 
**MirroredPorts** | Pointer to **[]int32** | Mirrored Ports Set | [optional] 
**NativeBridgeVlan** | Pointer to **int32** | Native Network Bridge Vlan. | [optional] 
**NativeNetworkId** | Pointer to **string** | Native Network ID, Native Network cannot be selected from Tagged Networks or Untagged Networks. | [optional] 
**NetworkTagsSetting** | Pointer to **int32** | Network Tags Setting should be a value as follows: 0: Allow All; 1: Block All; 2: Custom | [optional] 
**PoeMode** | Pointer to **int32** | Enter a value as follows: 0: off; 1: 802.3at/af. | [optional] 
**PortIsolationEnable** | Pointer to **bool** | Enable or disable port isolation. | [optional] 
**Pvid** | Pointer to **int32** | Pvid(only for lan port.) | [optional] 
**Status** | Pointer to **int32** | Enable port or not, status should be a value as follows: 0: disable; 1: enable.(When the port supports status.) | [optional] 
**StormCtrl** | Pointer to [**OsgPortStormCtrlOpenApiVO**](OsgPortStormCtrlOpenApiVO.md) | Storm Control | [optional] 
**TagBridgeVlanMap** | Pointer to **map[string][]int32** | Tagged VLANs configured on each bridge VLAN. The map key is the bridge VLAN ID, and the map value is the set of tagged VLAN IDs. | [optional] 
**TagNetworkIds** | Pointer to **[]string** | Tag Network IDs | [optional] 
**TagSet** | Pointer to **[]string** | Tag ID Set | [optional] 
**UntagBridgeVlanMap** | Pointer to **map[string][]int32** | Untagged VLANs configured on each bridge VLAN. The map key is the bridge VLAN ID, and the map value is the set of untagged VLAN IDs. | [optional] 
**UntagNetworkIds** | Pointer to **[]string** | Untag Network IDs | [optional] 

## Methods

### NewGatewayPortSettingConfig

`func NewGatewayPortSettingConfig() *GatewayPortSettingConfig`

NewGatewayPortSettingConfig instantiates a new GatewayPortSettingConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayPortSettingConfigWithDefaults

`func NewGatewayPortSettingConfigWithDefaults() *GatewayPortSettingConfig`

NewGatewayPortSettingConfigWithDefaults instantiates a new GatewayPortSettingConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandCtrl

`func (o *GatewayPortSettingConfig) GetBandCtrl() OsgPortBandCtrlOpenApiVO`

GetBandCtrl returns the BandCtrl field if non-nil, zero value otherwise.

### GetBandCtrlOk

`func (o *GatewayPortSettingConfig) GetBandCtrlOk() (*OsgPortBandCtrlOpenApiVO, bool)`

GetBandCtrlOk returns a tuple with the BandCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandCtrl

`func (o *GatewayPortSettingConfig) SetBandCtrl(v OsgPortBandCtrlOpenApiVO)`

SetBandCtrl sets BandCtrl field to given value.

### HasBandCtrl

`func (o *GatewayPortSettingConfig) HasBandCtrl() bool`

HasBandCtrl returns a boolean if a field has been set.

### GetBandWidthCtrlType

`func (o *GatewayPortSettingConfig) GetBandWidthCtrlType() int32`

GetBandWidthCtrlType returns the BandWidthCtrlType field if non-nil, zero value otherwise.

### GetBandWidthCtrlTypeOk

`func (o *GatewayPortSettingConfig) GetBandWidthCtrlTypeOk() (*int32, bool)`

GetBandWidthCtrlTypeOk returns a tuple with the BandWidthCtrlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandWidthCtrlType

`func (o *GatewayPortSettingConfig) SetBandWidthCtrlType(v int32)`

SetBandWidthCtrlType sets BandWidthCtrlType field to given value.

### HasBandWidthCtrlType

`func (o *GatewayPortSettingConfig) HasBandWidthCtrlType() bool`

HasBandWidthCtrlType returns a boolean if a field has been set.

### GetDslSettings

`func (o *GatewayPortSettingConfig) GetDslSettings() DslSettings`

GetDslSettings returns the DslSettings field if non-nil, zero value otherwise.

### GetDslSettingsOk

`func (o *GatewayPortSettingConfig) GetDslSettingsOk() (*DslSettings, bool)`

GetDslSettingsOk returns a tuple with the DslSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDslSettings

`func (o *GatewayPortSettingConfig) SetDslSettings(v DslSettings)`

SetDslSettings sets DslSettings field to given value.

### HasDslSettings

`func (o *GatewayPortSettingConfig) HasDslSettings() bool`

HasDslSettings returns a boolean if a field has been set.

### GetDuplex

`func (o *GatewayPortSettingConfig) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *GatewayPortSettingConfig) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *GatewayPortSettingConfig) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *GatewayPortSettingConfig) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetFlowControl

`func (o *GatewayPortSettingConfig) GetFlowControl() bool`

GetFlowControl returns the FlowControl field if non-nil, zero value otherwise.

### GetFlowControlOk

`func (o *GatewayPortSettingConfig) GetFlowControlOk() (*bool, bool)`

GetFlowControlOk returns a tuple with the FlowControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlowControl

`func (o *GatewayPortSettingConfig) SetFlowControl(v bool)`

SetFlowControl sets FlowControl field to given value.

### HasFlowControl

`func (o *GatewayPortSettingConfig) HasFlowControl() bool`

HasFlowControl returns a boolean if a field has been set.

### GetLinkSpeed

`func (o *GatewayPortSettingConfig) GetLinkSpeed() int32`

GetLinkSpeed returns the LinkSpeed field if non-nil, zero value otherwise.

### GetLinkSpeedOk

`func (o *GatewayPortSettingConfig) GetLinkSpeedOk() (*int32, bool)`

GetLinkSpeedOk returns a tuple with the LinkSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSpeed

`func (o *GatewayPortSettingConfig) SetLinkSpeed(v int32)`

SetLinkSpeed sets LinkSpeed field to given value.

### HasLinkSpeed

`func (o *GatewayPortSettingConfig) HasLinkSpeed() bool`

HasLinkSpeed returns a boolean if a field has been set.

### GetLoopbackControl

`func (o *GatewayPortSettingConfig) GetLoopbackControl() int32`

GetLoopbackControl returns the LoopbackControl field if non-nil, zero value otherwise.

### GetLoopbackControlOk

`func (o *GatewayPortSettingConfig) GetLoopbackControlOk() (*int32, bool)`

GetLoopbackControlOk returns a tuple with the LoopbackControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoopbackControl

`func (o *GatewayPortSettingConfig) SetLoopbackControl(v int32)`

SetLoopbackControl sets LoopbackControl field to given value.

### HasLoopbackControl

`func (o *GatewayPortSettingConfig) HasLoopbackControl() bool`

HasLoopbackControl returns a boolean if a field has been set.

### GetMirrorEnable

`func (o *GatewayPortSettingConfig) GetMirrorEnable() bool`

GetMirrorEnable returns the MirrorEnable field if non-nil, zero value otherwise.

### GetMirrorEnableOk

`func (o *GatewayPortSettingConfig) GetMirrorEnableOk() (*bool, bool)`

GetMirrorEnableOk returns a tuple with the MirrorEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirrorEnable

`func (o *GatewayPortSettingConfig) SetMirrorEnable(v bool)`

SetMirrorEnable sets MirrorEnable field to given value.

### HasMirrorEnable

`func (o *GatewayPortSettingConfig) HasMirrorEnable() bool`

HasMirrorEnable returns a boolean if a field has been set.

### GetMirrorMode

`func (o *GatewayPortSettingConfig) GetMirrorMode() int32`

GetMirrorMode returns the MirrorMode field if non-nil, zero value otherwise.

### GetMirrorModeOk

`func (o *GatewayPortSettingConfig) GetMirrorModeOk() (*int32, bool)`

GetMirrorModeOk returns a tuple with the MirrorMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirrorMode

`func (o *GatewayPortSettingConfig) SetMirrorMode(v int32)`

SetMirrorMode sets MirrorMode field to given value.

### HasMirrorMode

`func (o *GatewayPortSettingConfig) HasMirrorMode() bool`

HasMirrorMode returns a boolean if a field has been set.

### GetMirroredPorts

`func (o *GatewayPortSettingConfig) GetMirroredPorts() []int32`

GetMirroredPorts returns the MirroredPorts field if non-nil, zero value otherwise.

### GetMirroredPortsOk

`func (o *GatewayPortSettingConfig) GetMirroredPortsOk() (*[]int32, bool)`

GetMirroredPortsOk returns a tuple with the MirroredPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirroredPorts

`func (o *GatewayPortSettingConfig) SetMirroredPorts(v []int32)`

SetMirroredPorts sets MirroredPorts field to given value.

### HasMirroredPorts

`func (o *GatewayPortSettingConfig) HasMirroredPorts() bool`

HasMirroredPorts returns a boolean if a field has been set.

### GetNativeBridgeVlan

`func (o *GatewayPortSettingConfig) GetNativeBridgeVlan() int32`

GetNativeBridgeVlan returns the NativeBridgeVlan field if non-nil, zero value otherwise.

### GetNativeBridgeVlanOk

`func (o *GatewayPortSettingConfig) GetNativeBridgeVlanOk() (*int32, bool)`

GetNativeBridgeVlanOk returns a tuple with the NativeBridgeVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeBridgeVlan

`func (o *GatewayPortSettingConfig) SetNativeBridgeVlan(v int32)`

SetNativeBridgeVlan sets NativeBridgeVlan field to given value.

### HasNativeBridgeVlan

`func (o *GatewayPortSettingConfig) HasNativeBridgeVlan() bool`

HasNativeBridgeVlan returns a boolean if a field has been set.

### GetNativeNetworkId

`func (o *GatewayPortSettingConfig) GetNativeNetworkId() string`

GetNativeNetworkId returns the NativeNetworkId field if non-nil, zero value otherwise.

### GetNativeNetworkIdOk

`func (o *GatewayPortSettingConfig) GetNativeNetworkIdOk() (*string, bool)`

GetNativeNetworkIdOk returns a tuple with the NativeNetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeNetworkId

`func (o *GatewayPortSettingConfig) SetNativeNetworkId(v string)`

SetNativeNetworkId sets NativeNetworkId field to given value.

### HasNativeNetworkId

`func (o *GatewayPortSettingConfig) HasNativeNetworkId() bool`

HasNativeNetworkId returns a boolean if a field has been set.

### GetNetworkTagsSetting

`func (o *GatewayPortSettingConfig) GetNetworkTagsSetting() int32`

GetNetworkTagsSetting returns the NetworkTagsSetting field if non-nil, zero value otherwise.

### GetNetworkTagsSettingOk

`func (o *GatewayPortSettingConfig) GetNetworkTagsSettingOk() (*int32, bool)`

GetNetworkTagsSettingOk returns a tuple with the NetworkTagsSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkTagsSetting

`func (o *GatewayPortSettingConfig) SetNetworkTagsSetting(v int32)`

SetNetworkTagsSetting sets NetworkTagsSetting field to given value.

### HasNetworkTagsSetting

`func (o *GatewayPortSettingConfig) HasNetworkTagsSetting() bool`

HasNetworkTagsSetting returns a boolean if a field has been set.

### GetPoeMode

`func (o *GatewayPortSettingConfig) GetPoeMode() int32`

GetPoeMode returns the PoeMode field if non-nil, zero value otherwise.

### GetPoeModeOk

`func (o *GatewayPortSettingConfig) GetPoeModeOk() (*int32, bool)`

GetPoeModeOk returns a tuple with the PoeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeMode

`func (o *GatewayPortSettingConfig) SetPoeMode(v int32)`

SetPoeMode sets PoeMode field to given value.

### HasPoeMode

`func (o *GatewayPortSettingConfig) HasPoeMode() bool`

HasPoeMode returns a boolean if a field has been set.

### GetPortIsolationEnable

`func (o *GatewayPortSettingConfig) GetPortIsolationEnable() bool`

GetPortIsolationEnable returns the PortIsolationEnable field if non-nil, zero value otherwise.

### GetPortIsolationEnableOk

`func (o *GatewayPortSettingConfig) GetPortIsolationEnableOk() (*bool, bool)`

GetPortIsolationEnableOk returns a tuple with the PortIsolationEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortIsolationEnable

`func (o *GatewayPortSettingConfig) SetPortIsolationEnable(v bool)`

SetPortIsolationEnable sets PortIsolationEnable field to given value.

### HasPortIsolationEnable

`func (o *GatewayPortSettingConfig) HasPortIsolationEnable() bool`

HasPortIsolationEnable returns a boolean if a field has been set.

### GetPvid

`func (o *GatewayPortSettingConfig) GetPvid() int32`

GetPvid returns the Pvid field if non-nil, zero value otherwise.

### GetPvidOk

`func (o *GatewayPortSettingConfig) GetPvidOk() (*int32, bool)`

GetPvidOk returns a tuple with the Pvid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPvid

`func (o *GatewayPortSettingConfig) SetPvid(v int32)`

SetPvid sets Pvid field to given value.

### HasPvid

`func (o *GatewayPortSettingConfig) HasPvid() bool`

HasPvid returns a boolean if a field has been set.

### GetStatus

`func (o *GatewayPortSettingConfig) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GatewayPortSettingConfig) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GatewayPortSettingConfig) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GatewayPortSettingConfig) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStormCtrl

`func (o *GatewayPortSettingConfig) GetStormCtrl() OsgPortStormCtrlOpenApiVO`

GetStormCtrl returns the StormCtrl field if non-nil, zero value otherwise.

### GetStormCtrlOk

`func (o *GatewayPortSettingConfig) GetStormCtrlOk() (*OsgPortStormCtrlOpenApiVO, bool)`

GetStormCtrlOk returns a tuple with the StormCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStormCtrl

`func (o *GatewayPortSettingConfig) SetStormCtrl(v OsgPortStormCtrlOpenApiVO)`

SetStormCtrl sets StormCtrl field to given value.

### HasStormCtrl

`func (o *GatewayPortSettingConfig) HasStormCtrl() bool`

HasStormCtrl returns a boolean if a field has been set.

### GetTagBridgeVlanMap

`func (o *GatewayPortSettingConfig) GetTagBridgeVlanMap() map[string][]int32`

GetTagBridgeVlanMap returns the TagBridgeVlanMap field if non-nil, zero value otherwise.

### GetTagBridgeVlanMapOk

`func (o *GatewayPortSettingConfig) GetTagBridgeVlanMapOk() (*map[string][]int32, bool)`

GetTagBridgeVlanMapOk returns a tuple with the TagBridgeVlanMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagBridgeVlanMap

`func (o *GatewayPortSettingConfig) SetTagBridgeVlanMap(v map[string][]int32)`

SetTagBridgeVlanMap sets TagBridgeVlanMap field to given value.

### HasTagBridgeVlanMap

`func (o *GatewayPortSettingConfig) HasTagBridgeVlanMap() bool`

HasTagBridgeVlanMap returns a boolean if a field has been set.

### GetTagNetworkIds

`func (o *GatewayPortSettingConfig) GetTagNetworkIds() []string`

GetTagNetworkIds returns the TagNetworkIds field if non-nil, zero value otherwise.

### GetTagNetworkIdsOk

`func (o *GatewayPortSettingConfig) GetTagNetworkIdsOk() (*[]string, bool)`

GetTagNetworkIdsOk returns a tuple with the TagNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagNetworkIds

`func (o *GatewayPortSettingConfig) SetTagNetworkIds(v []string)`

SetTagNetworkIds sets TagNetworkIds field to given value.

### HasTagNetworkIds

`func (o *GatewayPortSettingConfig) HasTagNetworkIds() bool`

HasTagNetworkIds returns a boolean if a field has been set.

### GetTagSet

`func (o *GatewayPortSettingConfig) GetTagSet() []string`

GetTagSet returns the TagSet field if non-nil, zero value otherwise.

### GetTagSetOk

`func (o *GatewayPortSettingConfig) GetTagSetOk() (*[]string, bool)`

GetTagSetOk returns a tuple with the TagSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagSet

`func (o *GatewayPortSettingConfig) SetTagSet(v []string)`

SetTagSet sets TagSet field to given value.

### HasTagSet

`func (o *GatewayPortSettingConfig) HasTagSet() bool`

HasTagSet returns a boolean if a field has been set.

### GetUntagBridgeVlanMap

`func (o *GatewayPortSettingConfig) GetUntagBridgeVlanMap() map[string][]int32`

GetUntagBridgeVlanMap returns the UntagBridgeVlanMap field if non-nil, zero value otherwise.

### GetUntagBridgeVlanMapOk

`func (o *GatewayPortSettingConfig) GetUntagBridgeVlanMapOk() (*map[string][]int32, bool)`

GetUntagBridgeVlanMapOk returns a tuple with the UntagBridgeVlanMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntagBridgeVlanMap

`func (o *GatewayPortSettingConfig) SetUntagBridgeVlanMap(v map[string][]int32)`

SetUntagBridgeVlanMap sets UntagBridgeVlanMap field to given value.

### HasUntagBridgeVlanMap

`func (o *GatewayPortSettingConfig) HasUntagBridgeVlanMap() bool`

HasUntagBridgeVlanMap returns a boolean if a field has been set.

### GetUntagNetworkIds

`func (o *GatewayPortSettingConfig) GetUntagNetworkIds() []string`

GetUntagNetworkIds returns the UntagNetworkIds field if non-nil, zero value otherwise.

### GetUntagNetworkIdsOk

`func (o *GatewayPortSettingConfig) GetUntagNetworkIdsOk() (*[]string, bool)`

GetUntagNetworkIdsOk returns a tuple with the UntagNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntagNetworkIds

`func (o *GatewayPortSettingConfig) SetUntagNetworkIds(v []string)`

SetUntagNetworkIds sets UntagNetworkIds field to given value.

### HasUntagNetworkIds

`func (o *GatewayPortSettingConfig) HasUntagNetworkIds() bool`

HasUntagNetworkIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


