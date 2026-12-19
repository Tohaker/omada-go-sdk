# OsgPortConfigVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvailablePvidNames** | Pointer to [**[]OsgPvIdNameVO**](OsgPvIdNameVO.md) | Available PVID name options. | [optional] 
**AvailablePvids** | Pointer to **[]int32** | Available PVID options. | [optional] 
**BandCtrl** | Pointer to [**OsgPortBandCtrlVO**](OsgPortBandCtrlVO.md) | Rate limit configuration. | [optional] 
**BandWidthCtrlType** | Pointer to **int32** | Bandwidth control type, 0: off, 1: rate limit, 2: storm control. | [optional] 
**DslSettings** | Pointer to [**DslSettingsVO**](DslSettingsVO.md) | DSL port settings. | [optional] 
**Duplex** | Pointer to **int32** | Port duplex mode, 0: auto, 1: half, 2: full. | [optional] 
**ExtendModeEnable** | Pointer to **bool** | Extend mode enabled status. | [optional] 
**ExtendModeSupport** | Pointer to **bool** | Whether extend mode is supported. | [optional] 
**FlowControl** | Pointer to **bool** | Flow control enabled status. | [optional] 
**InPoeSchedule** | Pointer to **bool** | Indicates whether the port is selected by an enabled POE Schedule rule | [optional] 
**InPortEnableSchedule** | Pointer to **bool** | Indicates whether the port is selected by an enabled Port Enable Schedule rule | [optional] 
**IptvMode** | Pointer to **int32** | Port IPTV mode, 1 : Internet Mode, 2: IPTV mode, 3: IP Phone mode. Only available when mode is LAN. | [optional] 
**LinkSpeed** | Pointer to **int32** | Port link speed, 0: auto, 1: 10M, 2: 100M, 3: 1000M, 4: 2.5G, 5: 10G, 6: 5G. | [optional] 
**LoopbackControl** | Pointer to **int32** | Loopback control mode, 0: disabled, 1: port based, 3: VLAN based. | [optional] 
**MaxBandwidth** | Pointer to **int64** | Maximum port bandwidth. | [optional] 
**MirrorEnable** | Pointer to **bool** | Port mirroring enabled status. | [optional] 
**MirrorMode** | Pointer to **int32** | Port mirroring mode, 0: ingress, 1: egress, 2: ingress and egress. | [optional] 
**MirroredPorts** | Pointer to **[]int32** | Mirrored port numbers. | [optional] 
**NativeBridgeVlan** | Pointer to **int32** | Native Network Bridge Vlan. | [optional] 
**NativeNetworkId** | Pointer to **string** | Native Network ID, Native Network cannot be selected from Tagged Networks or Untagged Networks. | [optional] 
**NetworkAssociatedFields** | Pointer to [**OsgPortConfigVO**](OsgPortConfigVO.md) |  | [optional] 
**NetworkMode** | Pointer to **int32** | Network Mode, 0: Access 1: Trunk | [optional] 
**NetworkTagsSetting** | Pointer to **int32** | Network Tags Setting should be a value as follows: 0: Allow All; 1: Block All; 2: Custom | [optional] 
**PoeMode** | Pointer to **int32** | Port PoE enabled status, 0: off, 1: on. | [optional] 
**Port** | **int32** | Port serial number. | 
**PortCap** | Pointer to [**[]OsgLinkVO**](OsgLinkVO.md) | Supported port link capabilities. | [optional] 
**PortIsolationEnable** | Pointer to **bool** | Port isolation enabled status. | [optional] 
**PortList** | Pointer to **[]int32** | Port numbers for batch editing. | [optional] 
**PortStat** | Pointer to [**OsgPortStatVO**](OsgPortStatVO.md) | Port statistics. | [optional] 
**PortSupportPoe** | Pointer to **bool** | Whether the port supports PoE. | [optional] 
**Pvid** | Pointer to **int32** | Selected PVID. | [optional] 
**Resource** | Pointer to **int32** | Port configuration source. | [optional] 
**Status** | Pointer to **int32** | Port enabled status, 0: off, 1: on. | [optional] 
**StormCtrl** | Pointer to [**OsgPortStormCtrlVO**](OsgPortStormCtrlVO.md) | Storm control configuration. | [optional] 
**SupportBandWidthCtrl** | Pointer to **bool** | Whether bandwidth control is supported. | [optional] 
**SupportFlowControl** | Pointer to **bool** | Whether flow control configuration is supported. | [optional] 
**SupportLoopbackControl** | Pointer to **bool** | Whether loopback control is supported. | [optional] 
**SupportLoopbackControlPortBased** | Pointer to **bool** | Whether port-based loopback control is supported. | [optional] 
**SupportLoopbackControlSpanningTree** | Pointer to **bool** | Whether spanning-tree loopback control is supported. | [optional] 
**SupportLoopbackControlVlanBased** | Pointer to **bool** | Whether VLAN-based loopback control is supported. | [optional] 
**SupportMirror** | Pointer to **bool** | Whether port mirroring is supported. | [optional] 
**SupportPortControl** | Pointer to **bool** | Whether port status configuration is supported. | [optional] 
**SupportPortIsolation** | Pointer to **bool** | Whether port isolation is supported. | [optional] 
**SupportRateLimit** | Pointer to **bool** | Whether rate limiting is supported. | [optional] 
**SupportStormCtrl** | Pointer to **bool** | Whether storm control is supported. | [optional] 
**TagBridgeVlanMap** | Pointer to **map[string][]int32** | Tagged VLANs configured on each bridge VLAN. The map key is the bridge VLAN ID, and the map value is the set of tagged VLAN IDs. | [optional] 
**TagNetworkIds** | Pointer to **[]string** | Tag Network IDs | [optional] 
**TagSet** | Pointer to **[]string** | Port labels. | [optional] 
**UntagBridgeVlanMap** | Pointer to **map[string][]int32** | Untagged VLANs configured on each bridge VLAN. The map key is the bridge VLAN ID, and the map value is the set of untagged VLAN IDs. | [optional] 
**UntagNetworkIds** | Pointer to **[]string** | Untag Network IDs | [optional] 

## Methods

### NewOsgPortConfigVO

`func NewOsgPortConfigVO(port int32, ) *OsgPortConfigVO`

NewOsgPortConfigVO instantiates a new OsgPortConfigVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgPortConfigVOWithDefaults

`func NewOsgPortConfigVOWithDefaults() *OsgPortConfigVO`

NewOsgPortConfigVOWithDefaults instantiates a new OsgPortConfigVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailablePvidNames

`func (o *OsgPortConfigVO) GetAvailablePvidNames() []OsgPvIdNameVO`

GetAvailablePvidNames returns the AvailablePvidNames field if non-nil, zero value otherwise.

### GetAvailablePvidNamesOk

`func (o *OsgPortConfigVO) GetAvailablePvidNamesOk() (*[]OsgPvIdNameVO, bool)`

GetAvailablePvidNamesOk returns a tuple with the AvailablePvidNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailablePvidNames

`func (o *OsgPortConfigVO) SetAvailablePvidNames(v []OsgPvIdNameVO)`

SetAvailablePvidNames sets AvailablePvidNames field to given value.

### HasAvailablePvidNames

`func (o *OsgPortConfigVO) HasAvailablePvidNames() bool`

HasAvailablePvidNames returns a boolean if a field has been set.

### GetAvailablePvids

`func (o *OsgPortConfigVO) GetAvailablePvids() []int32`

GetAvailablePvids returns the AvailablePvids field if non-nil, zero value otherwise.

### GetAvailablePvidsOk

`func (o *OsgPortConfigVO) GetAvailablePvidsOk() (*[]int32, bool)`

GetAvailablePvidsOk returns a tuple with the AvailablePvids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailablePvids

`func (o *OsgPortConfigVO) SetAvailablePvids(v []int32)`

SetAvailablePvids sets AvailablePvids field to given value.

### HasAvailablePvids

`func (o *OsgPortConfigVO) HasAvailablePvids() bool`

HasAvailablePvids returns a boolean if a field has been set.

### GetBandCtrl

`func (o *OsgPortConfigVO) GetBandCtrl() OsgPortBandCtrlVO`

GetBandCtrl returns the BandCtrl field if non-nil, zero value otherwise.

### GetBandCtrlOk

`func (o *OsgPortConfigVO) GetBandCtrlOk() (*OsgPortBandCtrlVO, bool)`

GetBandCtrlOk returns a tuple with the BandCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandCtrl

`func (o *OsgPortConfigVO) SetBandCtrl(v OsgPortBandCtrlVO)`

SetBandCtrl sets BandCtrl field to given value.

### HasBandCtrl

`func (o *OsgPortConfigVO) HasBandCtrl() bool`

HasBandCtrl returns a boolean if a field has been set.

### GetBandWidthCtrlType

`func (o *OsgPortConfigVO) GetBandWidthCtrlType() int32`

GetBandWidthCtrlType returns the BandWidthCtrlType field if non-nil, zero value otherwise.

### GetBandWidthCtrlTypeOk

`func (o *OsgPortConfigVO) GetBandWidthCtrlTypeOk() (*int32, bool)`

GetBandWidthCtrlTypeOk returns a tuple with the BandWidthCtrlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandWidthCtrlType

`func (o *OsgPortConfigVO) SetBandWidthCtrlType(v int32)`

SetBandWidthCtrlType sets BandWidthCtrlType field to given value.

### HasBandWidthCtrlType

`func (o *OsgPortConfigVO) HasBandWidthCtrlType() bool`

HasBandWidthCtrlType returns a boolean if a field has been set.

### GetDslSettings

`func (o *OsgPortConfigVO) GetDslSettings() DslSettingsVO`

GetDslSettings returns the DslSettings field if non-nil, zero value otherwise.

### GetDslSettingsOk

`func (o *OsgPortConfigVO) GetDslSettingsOk() (*DslSettingsVO, bool)`

GetDslSettingsOk returns a tuple with the DslSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDslSettings

`func (o *OsgPortConfigVO) SetDslSettings(v DslSettingsVO)`

SetDslSettings sets DslSettings field to given value.

### HasDslSettings

`func (o *OsgPortConfigVO) HasDslSettings() bool`

HasDslSettings returns a boolean if a field has been set.

### GetDuplex

`func (o *OsgPortConfigVO) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *OsgPortConfigVO) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *OsgPortConfigVO) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *OsgPortConfigVO) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetExtendModeEnable

`func (o *OsgPortConfigVO) GetExtendModeEnable() bool`

GetExtendModeEnable returns the ExtendModeEnable field if non-nil, zero value otherwise.

### GetExtendModeEnableOk

`func (o *OsgPortConfigVO) GetExtendModeEnableOk() (*bool, bool)`

GetExtendModeEnableOk returns a tuple with the ExtendModeEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendModeEnable

`func (o *OsgPortConfigVO) SetExtendModeEnable(v bool)`

SetExtendModeEnable sets ExtendModeEnable field to given value.

### HasExtendModeEnable

`func (o *OsgPortConfigVO) HasExtendModeEnable() bool`

HasExtendModeEnable returns a boolean if a field has been set.

### GetExtendModeSupport

`func (o *OsgPortConfigVO) GetExtendModeSupport() bool`

GetExtendModeSupport returns the ExtendModeSupport field if non-nil, zero value otherwise.

### GetExtendModeSupportOk

`func (o *OsgPortConfigVO) GetExtendModeSupportOk() (*bool, bool)`

GetExtendModeSupportOk returns a tuple with the ExtendModeSupport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendModeSupport

`func (o *OsgPortConfigVO) SetExtendModeSupport(v bool)`

SetExtendModeSupport sets ExtendModeSupport field to given value.

### HasExtendModeSupport

`func (o *OsgPortConfigVO) HasExtendModeSupport() bool`

HasExtendModeSupport returns a boolean if a field has been set.

### GetFlowControl

`func (o *OsgPortConfigVO) GetFlowControl() bool`

GetFlowControl returns the FlowControl field if non-nil, zero value otherwise.

### GetFlowControlOk

`func (o *OsgPortConfigVO) GetFlowControlOk() (*bool, bool)`

GetFlowControlOk returns a tuple with the FlowControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlowControl

`func (o *OsgPortConfigVO) SetFlowControl(v bool)`

SetFlowControl sets FlowControl field to given value.

### HasFlowControl

`func (o *OsgPortConfigVO) HasFlowControl() bool`

HasFlowControl returns a boolean if a field has been set.

### GetInPoeSchedule

`func (o *OsgPortConfigVO) GetInPoeSchedule() bool`

GetInPoeSchedule returns the InPoeSchedule field if non-nil, zero value otherwise.

### GetInPoeScheduleOk

`func (o *OsgPortConfigVO) GetInPoeScheduleOk() (*bool, bool)`

GetInPoeScheduleOk returns a tuple with the InPoeSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInPoeSchedule

`func (o *OsgPortConfigVO) SetInPoeSchedule(v bool)`

SetInPoeSchedule sets InPoeSchedule field to given value.

### HasInPoeSchedule

`func (o *OsgPortConfigVO) HasInPoeSchedule() bool`

HasInPoeSchedule returns a boolean if a field has been set.

### GetInPortEnableSchedule

`func (o *OsgPortConfigVO) GetInPortEnableSchedule() bool`

GetInPortEnableSchedule returns the InPortEnableSchedule field if non-nil, zero value otherwise.

### GetInPortEnableScheduleOk

`func (o *OsgPortConfigVO) GetInPortEnableScheduleOk() (*bool, bool)`

GetInPortEnableScheduleOk returns a tuple with the InPortEnableSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInPortEnableSchedule

`func (o *OsgPortConfigVO) SetInPortEnableSchedule(v bool)`

SetInPortEnableSchedule sets InPortEnableSchedule field to given value.

### HasInPortEnableSchedule

`func (o *OsgPortConfigVO) HasInPortEnableSchedule() bool`

HasInPortEnableSchedule returns a boolean if a field has been set.

### GetIptvMode

`func (o *OsgPortConfigVO) GetIptvMode() int32`

GetIptvMode returns the IptvMode field if non-nil, zero value otherwise.

### GetIptvModeOk

`func (o *OsgPortConfigVO) GetIptvModeOk() (*int32, bool)`

GetIptvModeOk returns a tuple with the IptvMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIptvMode

`func (o *OsgPortConfigVO) SetIptvMode(v int32)`

SetIptvMode sets IptvMode field to given value.

### HasIptvMode

`func (o *OsgPortConfigVO) HasIptvMode() bool`

HasIptvMode returns a boolean if a field has been set.

### GetLinkSpeed

`func (o *OsgPortConfigVO) GetLinkSpeed() int32`

GetLinkSpeed returns the LinkSpeed field if non-nil, zero value otherwise.

### GetLinkSpeedOk

`func (o *OsgPortConfigVO) GetLinkSpeedOk() (*int32, bool)`

GetLinkSpeedOk returns a tuple with the LinkSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSpeed

`func (o *OsgPortConfigVO) SetLinkSpeed(v int32)`

SetLinkSpeed sets LinkSpeed field to given value.

### HasLinkSpeed

`func (o *OsgPortConfigVO) HasLinkSpeed() bool`

HasLinkSpeed returns a boolean if a field has been set.

### GetLoopbackControl

`func (o *OsgPortConfigVO) GetLoopbackControl() int32`

GetLoopbackControl returns the LoopbackControl field if non-nil, zero value otherwise.

### GetLoopbackControlOk

`func (o *OsgPortConfigVO) GetLoopbackControlOk() (*int32, bool)`

GetLoopbackControlOk returns a tuple with the LoopbackControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoopbackControl

`func (o *OsgPortConfigVO) SetLoopbackControl(v int32)`

SetLoopbackControl sets LoopbackControl field to given value.

### HasLoopbackControl

`func (o *OsgPortConfigVO) HasLoopbackControl() bool`

HasLoopbackControl returns a boolean if a field has been set.

### GetMaxBandwidth

`func (o *OsgPortConfigVO) GetMaxBandwidth() int64`

GetMaxBandwidth returns the MaxBandwidth field if non-nil, zero value otherwise.

### GetMaxBandwidthOk

`func (o *OsgPortConfigVO) GetMaxBandwidthOk() (*int64, bool)`

GetMaxBandwidthOk returns a tuple with the MaxBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxBandwidth

`func (o *OsgPortConfigVO) SetMaxBandwidth(v int64)`

SetMaxBandwidth sets MaxBandwidth field to given value.

### HasMaxBandwidth

`func (o *OsgPortConfigVO) HasMaxBandwidth() bool`

HasMaxBandwidth returns a boolean if a field has been set.

### GetMirrorEnable

`func (o *OsgPortConfigVO) GetMirrorEnable() bool`

GetMirrorEnable returns the MirrorEnable field if non-nil, zero value otherwise.

### GetMirrorEnableOk

`func (o *OsgPortConfigVO) GetMirrorEnableOk() (*bool, bool)`

GetMirrorEnableOk returns a tuple with the MirrorEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirrorEnable

`func (o *OsgPortConfigVO) SetMirrorEnable(v bool)`

SetMirrorEnable sets MirrorEnable field to given value.

### HasMirrorEnable

`func (o *OsgPortConfigVO) HasMirrorEnable() bool`

HasMirrorEnable returns a boolean if a field has been set.

### GetMirrorMode

`func (o *OsgPortConfigVO) GetMirrorMode() int32`

GetMirrorMode returns the MirrorMode field if non-nil, zero value otherwise.

### GetMirrorModeOk

`func (o *OsgPortConfigVO) GetMirrorModeOk() (*int32, bool)`

GetMirrorModeOk returns a tuple with the MirrorMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirrorMode

`func (o *OsgPortConfigVO) SetMirrorMode(v int32)`

SetMirrorMode sets MirrorMode field to given value.

### HasMirrorMode

`func (o *OsgPortConfigVO) HasMirrorMode() bool`

HasMirrorMode returns a boolean if a field has been set.

### GetMirroredPorts

`func (o *OsgPortConfigVO) GetMirroredPorts() []int32`

GetMirroredPorts returns the MirroredPorts field if non-nil, zero value otherwise.

### GetMirroredPortsOk

`func (o *OsgPortConfigVO) GetMirroredPortsOk() (*[]int32, bool)`

GetMirroredPortsOk returns a tuple with the MirroredPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMirroredPorts

`func (o *OsgPortConfigVO) SetMirroredPorts(v []int32)`

SetMirroredPorts sets MirroredPorts field to given value.

### HasMirroredPorts

`func (o *OsgPortConfigVO) HasMirroredPorts() bool`

HasMirroredPorts returns a boolean if a field has been set.

### GetNativeBridgeVlan

`func (o *OsgPortConfigVO) GetNativeBridgeVlan() int32`

GetNativeBridgeVlan returns the NativeBridgeVlan field if non-nil, zero value otherwise.

### GetNativeBridgeVlanOk

`func (o *OsgPortConfigVO) GetNativeBridgeVlanOk() (*int32, bool)`

GetNativeBridgeVlanOk returns a tuple with the NativeBridgeVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeBridgeVlan

`func (o *OsgPortConfigVO) SetNativeBridgeVlan(v int32)`

SetNativeBridgeVlan sets NativeBridgeVlan field to given value.

### HasNativeBridgeVlan

`func (o *OsgPortConfigVO) HasNativeBridgeVlan() bool`

HasNativeBridgeVlan returns a boolean if a field has been set.

### GetNativeNetworkId

`func (o *OsgPortConfigVO) GetNativeNetworkId() string`

GetNativeNetworkId returns the NativeNetworkId field if non-nil, zero value otherwise.

### GetNativeNetworkIdOk

`func (o *OsgPortConfigVO) GetNativeNetworkIdOk() (*string, bool)`

GetNativeNetworkIdOk returns a tuple with the NativeNetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeNetworkId

`func (o *OsgPortConfigVO) SetNativeNetworkId(v string)`

SetNativeNetworkId sets NativeNetworkId field to given value.

### HasNativeNetworkId

`func (o *OsgPortConfigVO) HasNativeNetworkId() bool`

HasNativeNetworkId returns a boolean if a field has been set.

### GetNetworkAssociatedFields

`func (o *OsgPortConfigVO) GetNetworkAssociatedFields() OsgPortConfigVO`

GetNetworkAssociatedFields returns the NetworkAssociatedFields field if non-nil, zero value otherwise.

### GetNetworkAssociatedFieldsOk

`func (o *OsgPortConfigVO) GetNetworkAssociatedFieldsOk() (*OsgPortConfigVO, bool)`

GetNetworkAssociatedFieldsOk returns a tuple with the NetworkAssociatedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkAssociatedFields

`func (o *OsgPortConfigVO) SetNetworkAssociatedFields(v OsgPortConfigVO)`

SetNetworkAssociatedFields sets NetworkAssociatedFields field to given value.

### HasNetworkAssociatedFields

`func (o *OsgPortConfigVO) HasNetworkAssociatedFields() bool`

HasNetworkAssociatedFields returns a boolean if a field has been set.

### GetNetworkMode

`func (o *OsgPortConfigVO) GetNetworkMode() int32`

GetNetworkMode returns the NetworkMode field if non-nil, zero value otherwise.

### GetNetworkModeOk

`func (o *OsgPortConfigVO) GetNetworkModeOk() (*int32, bool)`

GetNetworkModeOk returns a tuple with the NetworkMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMode

`func (o *OsgPortConfigVO) SetNetworkMode(v int32)`

SetNetworkMode sets NetworkMode field to given value.

### HasNetworkMode

`func (o *OsgPortConfigVO) HasNetworkMode() bool`

HasNetworkMode returns a boolean if a field has been set.

### GetNetworkTagsSetting

`func (o *OsgPortConfigVO) GetNetworkTagsSetting() int32`

GetNetworkTagsSetting returns the NetworkTagsSetting field if non-nil, zero value otherwise.

### GetNetworkTagsSettingOk

`func (o *OsgPortConfigVO) GetNetworkTagsSettingOk() (*int32, bool)`

GetNetworkTagsSettingOk returns a tuple with the NetworkTagsSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkTagsSetting

`func (o *OsgPortConfigVO) SetNetworkTagsSetting(v int32)`

SetNetworkTagsSetting sets NetworkTagsSetting field to given value.

### HasNetworkTagsSetting

`func (o *OsgPortConfigVO) HasNetworkTagsSetting() bool`

HasNetworkTagsSetting returns a boolean if a field has been set.

### GetPoeMode

`func (o *OsgPortConfigVO) GetPoeMode() int32`

GetPoeMode returns the PoeMode field if non-nil, zero value otherwise.

### GetPoeModeOk

`func (o *OsgPortConfigVO) GetPoeModeOk() (*int32, bool)`

GetPoeModeOk returns a tuple with the PoeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeMode

`func (o *OsgPortConfigVO) SetPoeMode(v int32)`

SetPoeMode sets PoeMode field to given value.

### HasPoeMode

`func (o *OsgPortConfigVO) HasPoeMode() bool`

HasPoeMode returns a boolean if a field has been set.

### GetPort

`func (o *OsgPortConfigVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OsgPortConfigVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OsgPortConfigVO) SetPort(v int32)`

SetPort sets Port field to given value.


### GetPortCap

`func (o *OsgPortConfigVO) GetPortCap() []OsgLinkVO`

GetPortCap returns the PortCap field if non-nil, zero value otherwise.

### GetPortCapOk

`func (o *OsgPortConfigVO) GetPortCapOk() (*[]OsgLinkVO, bool)`

GetPortCapOk returns a tuple with the PortCap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortCap

`func (o *OsgPortConfigVO) SetPortCap(v []OsgLinkVO)`

SetPortCap sets PortCap field to given value.

### HasPortCap

`func (o *OsgPortConfigVO) HasPortCap() bool`

HasPortCap returns a boolean if a field has been set.

### GetPortIsolationEnable

`func (o *OsgPortConfigVO) GetPortIsolationEnable() bool`

GetPortIsolationEnable returns the PortIsolationEnable field if non-nil, zero value otherwise.

### GetPortIsolationEnableOk

`func (o *OsgPortConfigVO) GetPortIsolationEnableOk() (*bool, bool)`

GetPortIsolationEnableOk returns a tuple with the PortIsolationEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortIsolationEnable

`func (o *OsgPortConfigVO) SetPortIsolationEnable(v bool)`

SetPortIsolationEnable sets PortIsolationEnable field to given value.

### HasPortIsolationEnable

`func (o *OsgPortConfigVO) HasPortIsolationEnable() bool`

HasPortIsolationEnable returns a boolean if a field has been set.

### GetPortList

`func (o *OsgPortConfigVO) GetPortList() []int32`

GetPortList returns the PortList field if non-nil, zero value otherwise.

### GetPortListOk

`func (o *OsgPortConfigVO) GetPortListOk() (*[]int32, bool)`

GetPortListOk returns a tuple with the PortList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortList

`func (o *OsgPortConfigVO) SetPortList(v []int32)`

SetPortList sets PortList field to given value.

### HasPortList

`func (o *OsgPortConfigVO) HasPortList() bool`

HasPortList returns a boolean if a field has been set.

### GetPortStat

`func (o *OsgPortConfigVO) GetPortStat() OsgPortStatVO`

GetPortStat returns the PortStat field if non-nil, zero value otherwise.

### GetPortStatOk

`func (o *OsgPortConfigVO) GetPortStatOk() (*OsgPortStatVO, bool)`

GetPortStatOk returns a tuple with the PortStat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortStat

`func (o *OsgPortConfigVO) SetPortStat(v OsgPortStatVO)`

SetPortStat sets PortStat field to given value.

### HasPortStat

`func (o *OsgPortConfigVO) HasPortStat() bool`

HasPortStat returns a boolean if a field has been set.

### GetPortSupportPoe

`func (o *OsgPortConfigVO) GetPortSupportPoe() bool`

GetPortSupportPoe returns the PortSupportPoe field if non-nil, zero value otherwise.

### GetPortSupportPoeOk

`func (o *OsgPortConfigVO) GetPortSupportPoeOk() (*bool, bool)`

GetPortSupportPoeOk returns a tuple with the PortSupportPoe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortSupportPoe

`func (o *OsgPortConfigVO) SetPortSupportPoe(v bool)`

SetPortSupportPoe sets PortSupportPoe field to given value.

### HasPortSupportPoe

`func (o *OsgPortConfigVO) HasPortSupportPoe() bool`

HasPortSupportPoe returns a boolean if a field has been set.

### GetPvid

`func (o *OsgPortConfigVO) GetPvid() int32`

GetPvid returns the Pvid field if non-nil, zero value otherwise.

### GetPvidOk

`func (o *OsgPortConfigVO) GetPvidOk() (*int32, bool)`

GetPvidOk returns a tuple with the Pvid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPvid

`func (o *OsgPortConfigVO) SetPvid(v int32)`

SetPvid sets Pvid field to given value.

### HasPvid

`func (o *OsgPortConfigVO) HasPvid() bool`

HasPvid returns a boolean if a field has been set.

### GetResource

`func (o *OsgPortConfigVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *OsgPortConfigVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *OsgPortConfigVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *OsgPortConfigVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetStatus

`func (o *OsgPortConfigVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OsgPortConfigVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OsgPortConfigVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OsgPortConfigVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStormCtrl

`func (o *OsgPortConfigVO) GetStormCtrl() OsgPortStormCtrlVO`

GetStormCtrl returns the StormCtrl field if non-nil, zero value otherwise.

### GetStormCtrlOk

`func (o *OsgPortConfigVO) GetStormCtrlOk() (*OsgPortStormCtrlVO, bool)`

GetStormCtrlOk returns a tuple with the StormCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStormCtrl

`func (o *OsgPortConfigVO) SetStormCtrl(v OsgPortStormCtrlVO)`

SetStormCtrl sets StormCtrl field to given value.

### HasStormCtrl

`func (o *OsgPortConfigVO) HasStormCtrl() bool`

HasStormCtrl returns a boolean if a field has been set.

### GetSupportBandWidthCtrl

`func (o *OsgPortConfigVO) GetSupportBandWidthCtrl() bool`

GetSupportBandWidthCtrl returns the SupportBandWidthCtrl field if non-nil, zero value otherwise.

### GetSupportBandWidthCtrlOk

`func (o *OsgPortConfigVO) GetSupportBandWidthCtrlOk() (*bool, bool)`

GetSupportBandWidthCtrlOk returns a tuple with the SupportBandWidthCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportBandWidthCtrl

`func (o *OsgPortConfigVO) SetSupportBandWidthCtrl(v bool)`

SetSupportBandWidthCtrl sets SupportBandWidthCtrl field to given value.

### HasSupportBandWidthCtrl

`func (o *OsgPortConfigVO) HasSupportBandWidthCtrl() bool`

HasSupportBandWidthCtrl returns a boolean if a field has been set.

### GetSupportFlowControl

`func (o *OsgPortConfigVO) GetSupportFlowControl() bool`

GetSupportFlowControl returns the SupportFlowControl field if non-nil, zero value otherwise.

### GetSupportFlowControlOk

`func (o *OsgPortConfigVO) GetSupportFlowControlOk() (*bool, bool)`

GetSupportFlowControlOk returns a tuple with the SupportFlowControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportFlowControl

`func (o *OsgPortConfigVO) SetSupportFlowControl(v bool)`

SetSupportFlowControl sets SupportFlowControl field to given value.

### HasSupportFlowControl

`func (o *OsgPortConfigVO) HasSupportFlowControl() bool`

HasSupportFlowControl returns a boolean if a field has been set.

### GetSupportLoopbackControl

`func (o *OsgPortConfigVO) GetSupportLoopbackControl() bool`

GetSupportLoopbackControl returns the SupportLoopbackControl field if non-nil, zero value otherwise.

### GetSupportLoopbackControlOk

`func (o *OsgPortConfigVO) GetSupportLoopbackControlOk() (*bool, bool)`

GetSupportLoopbackControlOk returns a tuple with the SupportLoopbackControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoopbackControl

`func (o *OsgPortConfigVO) SetSupportLoopbackControl(v bool)`

SetSupportLoopbackControl sets SupportLoopbackControl field to given value.

### HasSupportLoopbackControl

`func (o *OsgPortConfigVO) HasSupportLoopbackControl() bool`

HasSupportLoopbackControl returns a boolean if a field has been set.

### GetSupportLoopbackControlPortBased

`func (o *OsgPortConfigVO) GetSupportLoopbackControlPortBased() bool`

GetSupportLoopbackControlPortBased returns the SupportLoopbackControlPortBased field if non-nil, zero value otherwise.

### GetSupportLoopbackControlPortBasedOk

`func (o *OsgPortConfigVO) GetSupportLoopbackControlPortBasedOk() (*bool, bool)`

GetSupportLoopbackControlPortBasedOk returns a tuple with the SupportLoopbackControlPortBased field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoopbackControlPortBased

`func (o *OsgPortConfigVO) SetSupportLoopbackControlPortBased(v bool)`

SetSupportLoopbackControlPortBased sets SupportLoopbackControlPortBased field to given value.

### HasSupportLoopbackControlPortBased

`func (o *OsgPortConfigVO) HasSupportLoopbackControlPortBased() bool`

HasSupportLoopbackControlPortBased returns a boolean if a field has been set.

### GetSupportLoopbackControlSpanningTree

`func (o *OsgPortConfigVO) GetSupportLoopbackControlSpanningTree() bool`

GetSupportLoopbackControlSpanningTree returns the SupportLoopbackControlSpanningTree field if non-nil, zero value otherwise.

### GetSupportLoopbackControlSpanningTreeOk

`func (o *OsgPortConfigVO) GetSupportLoopbackControlSpanningTreeOk() (*bool, bool)`

GetSupportLoopbackControlSpanningTreeOk returns a tuple with the SupportLoopbackControlSpanningTree field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoopbackControlSpanningTree

`func (o *OsgPortConfigVO) SetSupportLoopbackControlSpanningTree(v bool)`

SetSupportLoopbackControlSpanningTree sets SupportLoopbackControlSpanningTree field to given value.

### HasSupportLoopbackControlSpanningTree

`func (o *OsgPortConfigVO) HasSupportLoopbackControlSpanningTree() bool`

HasSupportLoopbackControlSpanningTree returns a boolean if a field has been set.

### GetSupportLoopbackControlVlanBased

`func (o *OsgPortConfigVO) GetSupportLoopbackControlVlanBased() bool`

GetSupportLoopbackControlVlanBased returns the SupportLoopbackControlVlanBased field if non-nil, zero value otherwise.

### GetSupportLoopbackControlVlanBasedOk

`func (o *OsgPortConfigVO) GetSupportLoopbackControlVlanBasedOk() (*bool, bool)`

GetSupportLoopbackControlVlanBasedOk returns a tuple with the SupportLoopbackControlVlanBased field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoopbackControlVlanBased

`func (o *OsgPortConfigVO) SetSupportLoopbackControlVlanBased(v bool)`

SetSupportLoopbackControlVlanBased sets SupportLoopbackControlVlanBased field to given value.

### HasSupportLoopbackControlVlanBased

`func (o *OsgPortConfigVO) HasSupportLoopbackControlVlanBased() bool`

HasSupportLoopbackControlVlanBased returns a boolean if a field has been set.

### GetSupportMirror

`func (o *OsgPortConfigVO) GetSupportMirror() bool`

GetSupportMirror returns the SupportMirror field if non-nil, zero value otherwise.

### GetSupportMirrorOk

`func (o *OsgPortConfigVO) GetSupportMirrorOk() (*bool, bool)`

GetSupportMirrorOk returns a tuple with the SupportMirror field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMirror

`func (o *OsgPortConfigVO) SetSupportMirror(v bool)`

SetSupportMirror sets SupportMirror field to given value.

### HasSupportMirror

`func (o *OsgPortConfigVO) HasSupportMirror() bool`

HasSupportMirror returns a boolean if a field has been set.

### GetSupportPortControl

`func (o *OsgPortConfigVO) GetSupportPortControl() bool`

GetSupportPortControl returns the SupportPortControl field if non-nil, zero value otherwise.

### GetSupportPortControlOk

`func (o *OsgPortConfigVO) GetSupportPortControlOk() (*bool, bool)`

GetSupportPortControlOk returns a tuple with the SupportPortControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPortControl

`func (o *OsgPortConfigVO) SetSupportPortControl(v bool)`

SetSupportPortControl sets SupportPortControl field to given value.

### HasSupportPortControl

`func (o *OsgPortConfigVO) HasSupportPortControl() bool`

HasSupportPortControl returns a boolean if a field has been set.

### GetSupportPortIsolation

`func (o *OsgPortConfigVO) GetSupportPortIsolation() bool`

GetSupportPortIsolation returns the SupportPortIsolation field if non-nil, zero value otherwise.

### GetSupportPortIsolationOk

`func (o *OsgPortConfigVO) GetSupportPortIsolationOk() (*bool, bool)`

GetSupportPortIsolationOk returns a tuple with the SupportPortIsolation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPortIsolation

`func (o *OsgPortConfigVO) SetSupportPortIsolation(v bool)`

SetSupportPortIsolation sets SupportPortIsolation field to given value.

### HasSupportPortIsolation

`func (o *OsgPortConfigVO) HasSupportPortIsolation() bool`

HasSupportPortIsolation returns a boolean if a field has been set.

### GetSupportRateLimit

`func (o *OsgPortConfigVO) GetSupportRateLimit() bool`

GetSupportRateLimit returns the SupportRateLimit field if non-nil, zero value otherwise.

### GetSupportRateLimitOk

`func (o *OsgPortConfigVO) GetSupportRateLimitOk() (*bool, bool)`

GetSupportRateLimitOk returns a tuple with the SupportRateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRateLimit

`func (o *OsgPortConfigVO) SetSupportRateLimit(v bool)`

SetSupportRateLimit sets SupportRateLimit field to given value.

### HasSupportRateLimit

`func (o *OsgPortConfigVO) HasSupportRateLimit() bool`

HasSupportRateLimit returns a boolean if a field has been set.

### GetSupportStormCtrl

`func (o *OsgPortConfigVO) GetSupportStormCtrl() bool`

GetSupportStormCtrl returns the SupportStormCtrl field if non-nil, zero value otherwise.

### GetSupportStormCtrlOk

`func (o *OsgPortConfigVO) GetSupportStormCtrlOk() (*bool, bool)`

GetSupportStormCtrlOk returns a tuple with the SupportStormCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportStormCtrl

`func (o *OsgPortConfigVO) SetSupportStormCtrl(v bool)`

SetSupportStormCtrl sets SupportStormCtrl field to given value.

### HasSupportStormCtrl

`func (o *OsgPortConfigVO) HasSupportStormCtrl() bool`

HasSupportStormCtrl returns a boolean if a field has been set.

### GetTagBridgeVlanMap

`func (o *OsgPortConfigVO) GetTagBridgeVlanMap() map[string][]int32`

GetTagBridgeVlanMap returns the TagBridgeVlanMap field if non-nil, zero value otherwise.

### GetTagBridgeVlanMapOk

`func (o *OsgPortConfigVO) GetTagBridgeVlanMapOk() (*map[string][]int32, bool)`

GetTagBridgeVlanMapOk returns a tuple with the TagBridgeVlanMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagBridgeVlanMap

`func (o *OsgPortConfigVO) SetTagBridgeVlanMap(v map[string][]int32)`

SetTagBridgeVlanMap sets TagBridgeVlanMap field to given value.

### HasTagBridgeVlanMap

`func (o *OsgPortConfigVO) HasTagBridgeVlanMap() bool`

HasTagBridgeVlanMap returns a boolean if a field has been set.

### GetTagNetworkIds

`func (o *OsgPortConfigVO) GetTagNetworkIds() []string`

GetTagNetworkIds returns the TagNetworkIds field if non-nil, zero value otherwise.

### GetTagNetworkIdsOk

`func (o *OsgPortConfigVO) GetTagNetworkIdsOk() (*[]string, bool)`

GetTagNetworkIdsOk returns a tuple with the TagNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagNetworkIds

`func (o *OsgPortConfigVO) SetTagNetworkIds(v []string)`

SetTagNetworkIds sets TagNetworkIds field to given value.

### HasTagNetworkIds

`func (o *OsgPortConfigVO) HasTagNetworkIds() bool`

HasTagNetworkIds returns a boolean if a field has been set.

### GetTagSet

`func (o *OsgPortConfigVO) GetTagSet() []string`

GetTagSet returns the TagSet field if non-nil, zero value otherwise.

### GetTagSetOk

`func (o *OsgPortConfigVO) GetTagSetOk() (*[]string, bool)`

GetTagSetOk returns a tuple with the TagSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagSet

`func (o *OsgPortConfigVO) SetTagSet(v []string)`

SetTagSet sets TagSet field to given value.

### HasTagSet

`func (o *OsgPortConfigVO) HasTagSet() bool`

HasTagSet returns a boolean if a field has been set.

### GetUntagBridgeVlanMap

`func (o *OsgPortConfigVO) GetUntagBridgeVlanMap() map[string][]int32`

GetUntagBridgeVlanMap returns the UntagBridgeVlanMap field if non-nil, zero value otherwise.

### GetUntagBridgeVlanMapOk

`func (o *OsgPortConfigVO) GetUntagBridgeVlanMapOk() (*map[string][]int32, bool)`

GetUntagBridgeVlanMapOk returns a tuple with the UntagBridgeVlanMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntagBridgeVlanMap

`func (o *OsgPortConfigVO) SetUntagBridgeVlanMap(v map[string][]int32)`

SetUntagBridgeVlanMap sets UntagBridgeVlanMap field to given value.

### HasUntagBridgeVlanMap

`func (o *OsgPortConfigVO) HasUntagBridgeVlanMap() bool`

HasUntagBridgeVlanMap returns a boolean if a field has been set.

### GetUntagNetworkIds

`func (o *OsgPortConfigVO) GetUntagNetworkIds() []string`

GetUntagNetworkIds returns the UntagNetworkIds field if non-nil, zero value otherwise.

### GetUntagNetworkIdsOk

`func (o *OsgPortConfigVO) GetUntagNetworkIdsOk() (*[]string, bool)`

GetUntagNetworkIdsOk returns a tuple with the UntagNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntagNetworkIds

`func (o *OsgPortConfigVO) SetUntagNetworkIds(v []string)`

SetUntagNetworkIds sets UntagNetworkIds field to given value.

### HasUntagNetworkIds

`func (o *OsgPortConfigVO) HasUntagNetworkIds() bool`

HasUntagNetworkIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


