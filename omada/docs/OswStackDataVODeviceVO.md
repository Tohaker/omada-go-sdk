# OswStackDataVODeviceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AbnormalReason** | Pointer to **int32** | Reason for an abnormal stack state; see StackAbnormalReasonEnum and StackLicenseStatusEnum. | [optional] 
**CustomLagIds** | Pointer to **[]int32** | The lag ids that has some vlan not included in port vlan. | [optional] 
**CustomStandardPorts** | Pointer to **[]string** | The standard ports that has some vlan not included in port vlan. | [optional] 
**DevCap** | Pointer to [**OswDevCapVO**](OswDevCapVO.md) | Capabilities reported by the stack device. | [optional] 
**DhcpPresetOptions** | Pointer to [**[]DhcpOptionAppVO**](DhcpOptionAppVO.md) | The preset DHCP options available for the stack. | [optional] 
**DhcpRangePoolSize** | Pointer to **int32** | Number of addresses available in the DHCP range pool. | [optional] 
**Id** | Pointer to **string** | Stack ID. | [optional] 
**Lags** | Pointer to [**[]OswLagStatusVO**](OswLagStatusVO.md) | Link aggregation group status for the stack. | [optional] 
**MasterMac** | Pointer to **string** | MAC address of the stack master device. | [optional] 
**MaxCustomDhcpOptionStringLength** | Pointer to **int32** | Maximum length, in characters, of a custom DHCP option string. | [optional] 
**Member** | Pointer to [**[]DeviceVO**](DeviceVO.md) | Devices that belong to the stack. | [optional] 
**Model** | Pointer to **string** | Model of device,for example:EAP225 | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device,for example:3.0 | [optional] 
**ShowModel** | Pointer to **string** | Model complex shown in the front end.Ap：model+(country)+modelVersion,EAP225(EU) v3.0  Gateway/Switch：model+modelVersion,Osg v3.0 | [optional] 
**StackId** | Pointer to **string** | kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead | [optional] 
**StackName** | Pointer to **string** | Name of the stack group. | [optional] 
**StackStatus** | Pointer to **int32** | Stack status code; see StackStatusEnum. | [optional] 
**SupportAutoAddVlan** | Pointer to **bool** | Whether the stack supports automatically adding VLANs. | [optional] 
**SupportCustomDhcpOption** | Pointer to **bool** | Whether the stack supports custom DHCP options. | [optional] 
**SupportDhcpRange** | Pointer to **bool** | Whether the stack supports DHCP ranges. | [optional] 
**SupportGetInterfaceInfo** | Pointer to **bool** | Whether the device supports getting interface information | [optional] 
**SupportLayout** | Pointer to **bool** | Whether the device supports reporting port layout information. | [optional] 
**SupportVlanIfIpv6** | Pointer to **bool** | Whether VLAN interface on this stack support IPv6 configuration. | [optional] 
**SupportVrf** | Pointer to **bool** | Whether the stack supports VRF. | [optional] 
**UnSelectedablePorts** | Pointer to [**[]PortVO**](PortVO.md) | The unSelectedable ports of the device. | [optional] 

## Methods

### NewOswStackDataVODeviceVO

`func NewOswStackDataVODeviceVO() *OswStackDataVODeviceVO`

NewOswStackDataVODeviceVO instantiates a new OswStackDataVODeviceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswStackDataVODeviceVOWithDefaults

`func NewOswStackDataVODeviceVOWithDefaults() *OswStackDataVODeviceVO`

NewOswStackDataVODeviceVOWithDefaults instantiates a new OswStackDataVODeviceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAbnormalReason

`func (o *OswStackDataVODeviceVO) GetAbnormalReason() int32`

GetAbnormalReason returns the AbnormalReason field if non-nil, zero value otherwise.

### GetAbnormalReasonOk

`func (o *OswStackDataVODeviceVO) GetAbnormalReasonOk() (*int32, bool)`

GetAbnormalReasonOk returns a tuple with the AbnormalReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbnormalReason

`func (o *OswStackDataVODeviceVO) SetAbnormalReason(v int32)`

SetAbnormalReason sets AbnormalReason field to given value.

### HasAbnormalReason

`func (o *OswStackDataVODeviceVO) HasAbnormalReason() bool`

HasAbnormalReason returns a boolean if a field has been set.

### GetCustomLagIds

`func (o *OswStackDataVODeviceVO) GetCustomLagIds() []int32`

GetCustomLagIds returns the CustomLagIds field if non-nil, zero value otherwise.

### GetCustomLagIdsOk

`func (o *OswStackDataVODeviceVO) GetCustomLagIdsOk() (*[]int32, bool)`

GetCustomLagIdsOk returns a tuple with the CustomLagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomLagIds

`func (o *OswStackDataVODeviceVO) SetCustomLagIds(v []int32)`

SetCustomLagIds sets CustomLagIds field to given value.

### HasCustomLagIds

`func (o *OswStackDataVODeviceVO) HasCustomLagIds() bool`

HasCustomLagIds returns a boolean if a field has been set.

### GetCustomStandardPorts

`func (o *OswStackDataVODeviceVO) GetCustomStandardPorts() []string`

GetCustomStandardPorts returns the CustomStandardPorts field if non-nil, zero value otherwise.

### GetCustomStandardPortsOk

`func (o *OswStackDataVODeviceVO) GetCustomStandardPortsOk() (*[]string, bool)`

GetCustomStandardPortsOk returns a tuple with the CustomStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomStandardPorts

`func (o *OswStackDataVODeviceVO) SetCustomStandardPorts(v []string)`

SetCustomStandardPorts sets CustomStandardPorts field to given value.

### HasCustomStandardPorts

`func (o *OswStackDataVODeviceVO) HasCustomStandardPorts() bool`

HasCustomStandardPorts returns a boolean if a field has been set.

### GetDevCap

`func (o *OswStackDataVODeviceVO) GetDevCap() OswDevCapVO`

GetDevCap returns the DevCap field if non-nil, zero value otherwise.

### GetDevCapOk

`func (o *OswStackDataVODeviceVO) GetDevCapOk() (*OswDevCapVO, bool)`

GetDevCapOk returns a tuple with the DevCap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevCap

`func (o *OswStackDataVODeviceVO) SetDevCap(v OswDevCapVO)`

SetDevCap sets DevCap field to given value.

### HasDevCap

`func (o *OswStackDataVODeviceVO) HasDevCap() bool`

HasDevCap returns a boolean if a field has been set.

### GetDhcpPresetOptions

`func (o *OswStackDataVODeviceVO) GetDhcpPresetOptions() []DhcpOptionAppVO`

GetDhcpPresetOptions returns the DhcpPresetOptions field if non-nil, zero value otherwise.

### GetDhcpPresetOptionsOk

`func (o *OswStackDataVODeviceVO) GetDhcpPresetOptionsOk() (*[]DhcpOptionAppVO, bool)`

GetDhcpPresetOptionsOk returns a tuple with the DhcpPresetOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpPresetOptions

`func (o *OswStackDataVODeviceVO) SetDhcpPresetOptions(v []DhcpOptionAppVO)`

SetDhcpPresetOptions sets DhcpPresetOptions field to given value.

### HasDhcpPresetOptions

`func (o *OswStackDataVODeviceVO) HasDhcpPresetOptions() bool`

HasDhcpPresetOptions returns a boolean if a field has been set.

### GetDhcpRangePoolSize

`func (o *OswStackDataVODeviceVO) GetDhcpRangePoolSize() int32`

GetDhcpRangePoolSize returns the DhcpRangePoolSize field if non-nil, zero value otherwise.

### GetDhcpRangePoolSizeOk

`func (o *OswStackDataVODeviceVO) GetDhcpRangePoolSizeOk() (*int32, bool)`

GetDhcpRangePoolSizeOk returns a tuple with the DhcpRangePoolSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpRangePoolSize

`func (o *OswStackDataVODeviceVO) SetDhcpRangePoolSize(v int32)`

SetDhcpRangePoolSize sets DhcpRangePoolSize field to given value.

### HasDhcpRangePoolSize

`func (o *OswStackDataVODeviceVO) HasDhcpRangePoolSize() bool`

HasDhcpRangePoolSize returns a boolean if a field has been set.

### GetId

`func (o *OswStackDataVODeviceVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OswStackDataVODeviceVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OswStackDataVODeviceVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OswStackDataVODeviceVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLags

`func (o *OswStackDataVODeviceVO) GetLags() []OswLagStatusVO`

GetLags returns the Lags field if non-nil, zero value otherwise.

### GetLagsOk

`func (o *OswStackDataVODeviceVO) GetLagsOk() (*[]OswLagStatusVO, bool)`

GetLagsOk returns a tuple with the Lags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLags

`func (o *OswStackDataVODeviceVO) SetLags(v []OswLagStatusVO)`

SetLags sets Lags field to given value.

### HasLags

`func (o *OswStackDataVODeviceVO) HasLags() bool`

HasLags returns a boolean if a field has been set.

### GetMasterMac

`func (o *OswStackDataVODeviceVO) GetMasterMac() string`

GetMasterMac returns the MasterMac field if non-nil, zero value otherwise.

### GetMasterMacOk

`func (o *OswStackDataVODeviceVO) GetMasterMacOk() (*string, bool)`

GetMasterMacOk returns a tuple with the MasterMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMasterMac

`func (o *OswStackDataVODeviceVO) SetMasterMac(v string)`

SetMasterMac sets MasterMac field to given value.

### HasMasterMac

`func (o *OswStackDataVODeviceVO) HasMasterMac() bool`

HasMasterMac returns a boolean if a field has been set.

### GetMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVODeviceVO) GetMaxCustomDhcpOptionStringLength() int32`

GetMaxCustomDhcpOptionStringLength returns the MaxCustomDhcpOptionStringLength field if non-nil, zero value otherwise.

### GetMaxCustomDhcpOptionStringLengthOk

`func (o *OswStackDataVODeviceVO) GetMaxCustomDhcpOptionStringLengthOk() (*int32, bool)`

GetMaxCustomDhcpOptionStringLengthOk returns a tuple with the MaxCustomDhcpOptionStringLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVODeviceVO) SetMaxCustomDhcpOptionStringLength(v int32)`

SetMaxCustomDhcpOptionStringLength sets MaxCustomDhcpOptionStringLength field to given value.

### HasMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVODeviceVO) HasMaxCustomDhcpOptionStringLength() bool`

HasMaxCustomDhcpOptionStringLength returns a boolean if a field has been set.

### GetMember

`func (o *OswStackDataVODeviceVO) GetMember() []DeviceVO`

GetMember returns the Member field if non-nil, zero value otherwise.

### GetMemberOk

`func (o *OswStackDataVODeviceVO) GetMemberOk() (*[]DeviceVO, bool)`

GetMemberOk returns a tuple with the Member field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMember

`func (o *OswStackDataVODeviceVO) SetMember(v []DeviceVO)`

SetMember sets Member field to given value.

### HasMember

`func (o *OswStackDataVODeviceVO) HasMember() bool`

HasMember returns a boolean if a field has been set.

### GetModel

`func (o *OswStackDataVODeviceVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OswStackDataVODeviceVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OswStackDataVODeviceVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *OswStackDataVODeviceVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *OswStackDataVODeviceVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *OswStackDataVODeviceVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *OswStackDataVODeviceVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *OswStackDataVODeviceVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetShowModel

`func (o *OswStackDataVODeviceVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *OswStackDataVODeviceVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *OswStackDataVODeviceVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *OswStackDataVODeviceVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStackId

`func (o *OswStackDataVODeviceVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *OswStackDataVODeviceVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *OswStackDataVODeviceVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *OswStackDataVODeviceVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetStackName

`func (o *OswStackDataVODeviceVO) GetStackName() string`

GetStackName returns the StackName field if non-nil, zero value otherwise.

### GetStackNameOk

`func (o *OswStackDataVODeviceVO) GetStackNameOk() (*string, bool)`

GetStackNameOk returns a tuple with the StackName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackName

`func (o *OswStackDataVODeviceVO) SetStackName(v string)`

SetStackName sets StackName field to given value.

### HasStackName

`func (o *OswStackDataVODeviceVO) HasStackName() bool`

HasStackName returns a boolean if a field has been set.

### GetStackStatus

`func (o *OswStackDataVODeviceVO) GetStackStatus() int32`

GetStackStatus returns the StackStatus field if non-nil, zero value otherwise.

### GetStackStatusOk

`func (o *OswStackDataVODeviceVO) GetStackStatusOk() (*int32, bool)`

GetStackStatusOk returns a tuple with the StackStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackStatus

`func (o *OswStackDataVODeviceVO) SetStackStatus(v int32)`

SetStackStatus sets StackStatus field to given value.

### HasStackStatus

`func (o *OswStackDataVODeviceVO) HasStackStatus() bool`

HasStackStatus returns a boolean if a field has been set.

### GetSupportAutoAddVlan

`func (o *OswStackDataVODeviceVO) GetSupportAutoAddVlan() bool`

GetSupportAutoAddVlan returns the SupportAutoAddVlan field if non-nil, zero value otherwise.

### GetSupportAutoAddVlanOk

`func (o *OswStackDataVODeviceVO) GetSupportAutoAddVlanOk() (*bool, bool)`

GetSupportAutoAddVlanOk returns a tuple with the SupportAutoAddVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAutoAddVlan

`func (o *OswStackDataVODeviceVO) SetSupportAutoAddVlan(v bool)`

SetSupportAutoAddVlan sets SupportAutoAddVlan field to given value.

### HasSupportAutoAddVlan

`func (o *OswStackDataVODeviceVO) HasSupportAutoAddVlan() bool`

HasSupportAutoAddVlan returns a boolean if a field has been set.

### GetSupportCustomDhcpOption

`func (o *OswStackDataVODeviceVO) GetSupportCustomDhcpOption() bool`

GetSupportCustomDhcpOption returns the SupportCustomDhcpOption field if non-nil, zero value otherwise.

### GetSupportCustomDhcpOptionOk

`func (o *OswStackDataVODeviceVO) GetSupportCustomDhcpOptionOk() (*bool, bool)`

GetSupportCustomDhcpOptionOk returns a tuple with the SupportCustomDhcpOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCustomDhcpOption

`func (o *OswStackDataVODeviceVO) SetSupportCustomDhcpOption(v bool)`

SetSupportCustomDhcpOption sets SupportCustomDhcpOption field to given value.

### HasSupportCustomDhcpOption

`func (o *OswStackDataVODeviceVO) HasSupportCustomDhcpOption() bool`

HasSupportCustomDhcpOption returns a boolean if a field has been set.

### GetSupportDhcpRange

`func (o *OswStackDataVODeviceVO) GetSupportDhcpRange() bool`

GetSupportDhcpRange returns the SupportDhcpRange field if non-nil, zero value otherwise.

### GetSupportDhcpRangeOk

`func (o *OswStackDataVODeviceVO) GetSupportDhcpRangeOk() (*bool, bool)`

GetSupportDhcpRangeOk returns a tuple with the SupportDhcpRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDhcpRange

`func (o *OswStackDataVODeviceVO) SetSupportDhcpRange(v bool)`

SetSupportDhcpRange sets SupportDhcpRange field to given value.

### HasSupportDhcpRange

`func (o *OswStackDataVODeviceVO) HasSupportDhcpRange() bool`

HasSupportDhcpRange returns a boolean if a field has been set.

### GetSupportGetInterfaceInfo

`func (o *OswStackDataVODeviceVO) GetSupportGetInterfaceInfo() bool`

GetSupportGetInterfaceInfo returns the SupportGetInterfaceInfo field if non-nil, zero value otherwise.

### GetSupportGetInterfaceInfoOk

`func (o *OswStackDataVODeviceVO) GetSupportGetInterfaceInfoOk() (*bool, bool)`

GetSupportGetInterfaceInfoOk returns a tuple with the SupportGetInterfaceInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportGetInterfaceInfo

`func (o *OswStackDataVODeviceVO) SetSupportGetInterfaceInfo(v bool)`

SetSupportGetInterfaceInfo sets SupportGetInterfaceInfo field to given value.

### HasSupportGetInterfaceInfo

`func (o *OswStackDataVODeviceVO) HasSupportGetInterfaceInfo() bool`

HasSupportGetInterfaceInfo returns a boolean if a field has been set.

### GetSupportLayout

`func (o *OswStackDataVODeviceVO) GetSupportLayout() bool`

GetSupportLayout returns the SupportLayout field if non-nil, zero value otherwise.

### GetSupportLayoutOk

`func (o *OswStackDataVODeviceVO) GetSupportLayoutOk() (*bool, bool)`

GetSupportLayoutOk returns a tuple with the SupportLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLayout

`func (o *OswStackDataVODeviceVO) SetSupportLayout(v bool)`

SetSupportLayout sets SupportLayout field to given value.

### HasSupportLayout

`func (o *OswStackDataVODeviceVO) HasSupportLayout() bool`

HasSupportLayout returns a boolean if a field has been set.

### GetSupportVlanIfIpv6

`func (o *OswStackDataVODeviceVO) GetSupportVlanIfIpv6() bool`

GetSupportVlanIfIpv6 returns the SupportVlanIfIpv6 field if non-nil, zero value otherwise.

### GetSupportVlanIfIpv6Ok

`func (o *OswStackDataVODeviceVO) GetSupportVlanIfIpv6Ok() (*bool, bool)`

GetSupportVlanIfIpv6Ok returns a tuple with the SupportVlanIfIpv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVlanIfIpv6

`func (o *OswStackDataVODeviceVO) SetSupportVlanIfIpv6(v bool)`

SetSupportVlanIfIpv6 sets SupportVlanIfIpv6 field to given value.

### HasSupportVlanIfIpv6

`func (o *OswStackDataVODeviceVO) HasSupportVlanIfIpv6() bool`

HasSupportVlanIfIpv6 returns a boolean if a field has been set.

### GetSupportVrf

`func (o *OswStackDataVODeviceVO) GetSupportVrf() bool`

GetSupportVrf returns the SupportVrf field if non-nil, zero value otherwise.

### GetSupportVrfOk

`func (o *OswStackDataVODeviceVO) GetSupportVrfOk() (*bool, bool)`

GetSupportVrfOk returns a tuple with the SupportVrf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVrf

`func (o *OswStackDataVODeviceVO) SetSupportVrf(v bool)`

SetSupportVrf sets SupportVrf field to given value.

### HasSupportVrf

`func (o *OswStackDataVODeviceVO) HasSupportVrf() bool`

HasSupportVrf returns a boolean if a field has been set.

### GetUnSelectedablePorts

`func (o *OswStackDataVODeviceVO) GetUnSelectedablePorts() []PortVO`

GetUnSelectedablePorts returns the UnSelectedablePorts field if non-nil, zero value otherwise.

### GetUnSelectedablePortsOk

`func (o *OswStackDataVODeviceVO) GetUnSelectedablePortsOk() (*[]PortVO, bool)`

GetUnSelectedablePortsOk returns a tuple with the UnSelectedablePorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnSelectedablePorts

`func (o *OswStackDataVODeviceVO) SetUnSelectedablePorts(v []PortVO)`

SetUnSelectedablePorts sets UnSelectedablePorts field to given value.

### HasUnSelectedablePorts

`func (o *OswStackDataVODeviceVO) HasUnSelectedablePorts() bool`

HasUnSelectedablePorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


