# OswStackDataVORebootScheduleDeviceInfo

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
**Member** | Pointer to [**[]RebootScheduleDeviceInfo**](RebootScheduleDeviceInfo.md) | Devices that belong to the stack. | [optional] 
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

### NewOswStackDataVORebootScheduleDeviceInfo

`func NewOswStackDataVORebootScheduleDeviceInfo() *OswStackDataVORebootScheduleDeviceInfo`

NewOswStackDataVORebootScheduleDeviceInfo instantiates a new OswStackDataVORebootScheduleDeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswStackDataVORebootScheduleDeviceInfoWithDefaults

`func NewOswStackDataVORebootScheduleDeviceInfoWithDefaults() *OswStackDataVORebootScheduleDeviceInfo`

NewOswStackDataVORebootScheduleDeviceInfoWithDefaults instantiates a new OswStackDataVORebootScheduleDeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAbnormalReason

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetAbnormalReason() int32`

GetAbnormalReason returns the AbnormalReason field if non-nil, zero value otherwise.

### GetAbnormalReasonOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetAbnormalReasonOk() (*int32, bool)`

GetAbnormalReasonOk returns a tuple with the AbnormalReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbnormalReason

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetAbnormalReason(v int32)`

SetAbnormalReason sets AbnormalReason field to given value.

### HasAbnormalReason

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasAbnormalReason() bool`

HasAbnormalReason returns a boolean if a field has been set.

### GetCustomLagIds

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetCustomLagIds() []int32`

GetCustomLagIds returns the CustomLagIds field if non-nil, zero value otherwise.

### GetCustomLagIdsOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetCustomLagIdsOk() (*[]int32, bool)`

GetCustomLagIdsOk returns a tuple with the CustomLagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomLagIds

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetCustomLagIds(v []int32)`

SetCustomLagIds sets CustomLagIds field to given value.

### HasCustomLagIds

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasCustomLagIds() bool`

HasCustomLagIds returns a boolean if a field has been set.

### GetCustomStandardPorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetCustomStandardPorts() []string`

GetCustomStandardPorts returns the CustomStandardPorts field if non-nil, zero value otherwise.

### GetCustomStandardPortsOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetCustomStandardPortsOk() (*[]string, bool)`

GetCustomStandardPortsOk returns a tuple with the CustomStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomStandardPorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetCustomStandardPorts(v []string)`

SetCustomStandardPorts sets CustomStandardPorts field to given value.

### HasCustomStandardPorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasCustomStandardPorts() bool`

HasCustomStandardPorts returns a boolean if a field has been set.

### GetDevCap

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDevCap() OswDevCapVO`

GetDevCap returns the DevCap field if non-nil, zero value otherwise.

### GetDevCapOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDevCapOk() (*OswDevCapVO, bool)`

GetDevCapOk returns a tuple with the DevCap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevCap

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetDevCap(v OswDevCapVO)`

SetDevCap sets DevCap field to given value.

### HasDevCap

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasDevCap() bool`

HasDevCap returns a boolean if a field has been set.

### GetDhcpPresetOptions

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDhcpPresetOptions() []DhcpOptionAppVO`

GetDhcpPresetOptions returns the DhcpPresetOptions field if non-nil, zero value otherwise.

### GetDhcpPresetOptionsOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDhcpPresetOptionsOk() (*[]DhcpOptionAppVO, bool)`

GetDhcpPresetOptionsOk returns a tuple with the DhcpPresetOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpPresetOptions

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetDhcpPresetOptions(v []DhcpOptionAppVO)`

SetDhcpPresetOptions sets DhcpPresetOptions field to given value.

### HasDhcpPresetOptions

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasDhcpPresetOptions() bool`

HasDhcpPresetOptions returns a boolean if a field has been set.

### GetDhcpRangePoolSize

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDhcpRangePoolSize() int32`

GetDhcpRangePoolSize returns the DhcpRangePoolSize field if non-nil, zero value otherwise.

### GetDhcpRangePoolSizeOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetDhcpRangePoolSizeOk() (*int32, bool)`

GetDhcpRangePoolSizeOk returns a tuple with the DhcpRangePoolSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpRangePoolSize

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetDhcpRangePoolSize(v int32)`

SetDhcpRangePoolSize sets DhcpRangePoolSize field to given value.

### HasDhcpRangePoolSize

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasDhcpRangePoolSize() bool`

HasDhcpRangePoolSize returns a boolean if a field has been set.

### GetId

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLags

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetLags() []OswLagStatusVO`

GetLags returns the Lags field if non-nil, zero value otherwise.

### GetLagsOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetLagsOk() (*[]OswLagStatusVO, bool)`

GetLagsOk returns a tuple with the Lags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLags

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetLags(v []OswLagStatusVO)`

SetLags sets Lags field to given value.

### HasLags

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasLags() bool`

HasLags returns a boolean if a field has been set.

### GetMasterMac

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMasterMac() string`

GetMasterMac returns the MasterMac field if non-nil, zero value otherwise.

### GetMasterMacOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMasterMacOk() (*string, bool)`

GetMasterMacOk returns a tuple with the MasterMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMasterMac

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetMasterMac(v string)`

SetMasterMac sets MasterMac field to given value.

### HasMasterMac

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasMasterMac() bool`

HasMasterMac returns a boolean if a field has been set.

### GetMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMaxCustomDhcpOptionStringLength() int32`

GetMaxCustomDhcpOptionStringLength returns the MaxCustomDhcpOptionStringLength field if non-nil, zero value otherwise.

### GetMaxCustomDhcpOptionStringLengthOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMaxCustomDhcpOptionStringLengthOk() (*int32, bool)`

GetMaxCustomDhcpOptionStringLengthOk returns a tuple with the MaxCustomDhcpOptionStringLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetMaxCustomDhcpOptionStringLength(v int32)`

SetMaxCustomDhcpOptionStringLength sets MaxCustomDhcpOptionStringLength field to given value.

### HasMaxCustomDhcpOptionStringLength

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasMaxCustomDhcpOptionStringLength() bool`

HasMaxCustomDhcpOptionStringLength returns a boolean if a field has been set.

### GetMember

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMember() []RebootScheduleDeviceInfo`

GetMember returns the Member field if non-nil, zero value otherwise.

### GetMemberOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetMemberOk() (*[]RebootScheduleDeviceInfo, bool)`

GetMemberOk returns a tuple with the Member field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMember

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetMember(v []RebootScheduleDeviceInfo)`

SetMember sets Member field to given value.

### HasMember

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasMember() bool`

HasMember returns a boolean if a field has been set.

### GetModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetShowModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStackId

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetStackName

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackName() string`

GetStackName returns the StackName field if non-nil, zero value otherwise.

### GetStackNameOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackNameOk() (*string, bool)`

GetStackNameOk returns a tuple with the StackName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackName

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetStackName(v string)`

SetStackName sets StackName field to given value.

### HasStackName

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasStackName() bool`

HasStackName returns a boolean if a field has been set.

### GetStackStatus

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackStatus() int32`

GetStackStatus returns the StackStatus field if non-nil, zero value otherwise.

### GetStackStatusOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetStackStatusOk() (*int32, bool)`

GetStackStatusOk returns a tuple with the StackStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackStatus

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetStackStatus(v int32)`

SetStackStatus sets StackStatus field to given value.

### HasStackStatus

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasStackStatus() bool`

HasStackStatus returns a boolean if a field has been set.

### GetSupportAutoAddVlan

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportAutoAddVlan() bool`

GetSupportAutoAddVlan returns the SupportAutoAddVlan field if non-nil, zero value otherwise.

### GetSupportAutoAddVlanOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportAutoAddVlanOk() (*bool, bool)`

GetSupportAutoAddVlanOk returns a tuple with the SupportAutoAddVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAutoAddVlan

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportAutoAddVlan(v bool)`

SetSupportAutoAddVlan sets SupportAutoAddVlan field to given value.

### HasSupportAutoAddVlan

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportAutoAddVlan() bool`

HasSupportAutoAddVlan returns a boolean if a field has been set.

### GetSupportCustomDhcpOption

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportCustomDhcpOption() bool`

GetSupportCustomDhcpOption returns the SupportCustomDhcpOption field if non-nil, zero value otherwise.

### GetSupportCustomDhcpOptionOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportCustomDhcpOptionOk() (*bool, bool)`

GetSupportCustomDhcpOptionOk returns a tuple with the SupportCustomDhcpOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCustomDhcpOption

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportCustomDhcpOption(v bool)`

SetSupportCustomDhcpOption sets SupportCustomDhcpOption field to given value.

### HasSupportCustomDhcpOption

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportCustomDhcpOption() bool`

HasSupportCustomDhcpOption returns a boolean if a field has been set.

### GetSupportDhcpRange

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportDhcpRange() bool`

GetSupportDhcpRange returns the SupportDhcpRange field if non-nil, zero value otherwise.

### GetSupportDhcpRangeOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportDhcpRangeOk() (*bool, bool)`

GetSupportDhcpRangeOk returns a tuple with the SupportDhcpRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDhcpRange

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportDhcpRange(v bool)`

SetSupportDhcpRange sets SupportDhcpRange field to given value.

### HasSupportDhcpRange

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportDhcpRange() bool`

HasSupportDhcpRange returns a boolean if a field has been set.

### GetSupportGetInterfaceInfo

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportGetInterfaceInfo() bool`

GetSupportGetInterfaceInfo returns the SupportGetInterfaceInfo field if non-nil, zero value otherwise.

### GetSupportGetInterfaceInfoOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportGetInterfaceInfoOk() (*bool, bool)`

GetSupportGetInterfaceInfoOk returns a tuple with the SupportGetInterfaceInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportGetInterfaceInfo

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportGetInterfaceInfo(v bool)`

SetSupportGetInterfaceInfo sets SupportGetInterfaceInfo field to given value.

### HasSupportGetInterfaceInfo

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportGetInterfaceInfo() bool`

HasSupportGetInterfaceInfo returns a boolean if a field has been set.

### GetSupportLayout

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportLayout() bool`

GetSupportLayout returns the SupportLayout field if non-nil, zero value otherwise.

### GetSupportLayoutOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportLayoutOk() (*bool, bool)`

GetSupportLayoutOk returns a tuple with the SupportLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLayout

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportLayout(v bool)`

SetSupportLayout sets SupportLayout field to given value.

### HasSupportLayout

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportLayout() bool`

HasSupportLayout returns a boolean if a field has been set.

### GetSupportVlanIfIpv6

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportVlanIfIpv6() bool`

GetSupportVlanIfIpv6 returns the SupportVlanIfIpv6 field if non-nil, zero value otherwise.

### GetSupportVlanIfIpv6Ok

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportVlanIfIpv6Ok() (*bool, bool)`

GetSupportVlanIfIpv6Ok returns a tuple with the SupportVlanIfIpv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVlanIfIpv6

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportVlanIfIpv6(v bool)`

SetSupportVlanIfIpv6 sets SupportVlanIfIpv6 field to given value.

### HasSupportVlanIfIpv6

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportVlanIfIpv6() bool`

HasSupportVlanIfIpv6 returns a boolean if a field has been set.

### GetSupportVrf

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportVrf() bool`

GetSupportVrf returns the SupportVrf field if non-nil, zero value otherwise.

### GetSupportVrfOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetSupportVrfOk() (*bool, bool)`

GetSupportVrfOk returns a tuple with the SupportVrf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVrf

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetSupportVrf(v bool)`

SetSupportVrf sets SupportVrf field to given value.

### HasSupportVrf

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasSupportVrf() bool`

HasSupportVrf returns a boolean if a field has been set.

### GetUnSelectedablePorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetUnSelectedablePorts() []PortVO`

GetUnSelectedablePorts returns the UnSelectedablePorts field if non-nil, zero value otherwise.

### GetUnSelectedablePortsOk

`func (o *OswStackDataVORebootScheduleDeviceInfo) GetUnSelectedablePortsOk() (*[]PortVO, bool)`

GetUnSelectedablePortsOk returns a tuple with the UnSelectedablePorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnSelectedablePorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) SetUnSelectedablePorts(v []PortVO)`

SetUnSelectedablePorts sets UnSelectedablePorts field to given value.

### HasUnSelectedablePorts

`func (o *OswStackDataVORebootScheduleDeviceInfo) HasUnSelectedablePorts() bool`

HasUnSelectedablePorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


