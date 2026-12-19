# ApPortDetailsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BandwidthControl** | Pointer to [**ApPortBandwidthControlOpenApiVO**](ApPortBandwidthControlOpenApiVO.md) | Port bandwidth control configuration and capability. | [optional] 
**PoeSetting** | Pointer to [**ApPortPoeSettingOpenApiVO**](ApPortPoeSettingOpenApiVO.md) | Port PoE configuration and PoE-related status. | [optional] 
**Port** | Pointer to [**ApPortInfoOpenApiVO**](ApPortInfoOpenApiVO.md) | Port identity and basic information. | [optional] 
**PortEnableSetting** | Pointer to [**ApPortEnableSettingOpenApiVO**](ApPortEnableSettingOpenApiVO.md) | Port enable configuration and related capability. | [optional] 
**PortStatus** | Pointer to [**ApPortStatusOpenApiVO**](ApPortStatusOpenApiVO.md) | Port real-time status. | [optional] 
**VlanSetting** | Pointer to [**ApPortVlanSettingOpenApiVO**](ApPortVlanSettingOpenApiVO.md) | Port VLAN configuration and VLAN-related capabilities. | [optional] 

## Methods

### NewApPortDetailsOpenApiVO

`func NewApPortDetailsOpenApiVO() *ApPortDetailsOpenApiVO`

NewApPortDetailsOpenApiVO instantiates a new ApPortDetailsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortDetailsOpenApiVOWithDefaults

`func NewApPortDetailsOpenApiVOWithDefaults() *ApPortDetailsOpenApiVO`

NewApPortDetailsOpenApiVOWithDefaults instantiates a new ApPortDetailsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandwidthControl

`func (o *ApPortDetailsOpenApiVO) GetBandwidthControl() ApPortBandwidthControlOpenApiVO`

GetBandwidthControl returns the BandwidthControl field if non-nil, zero value otherwise.

### GetBandwidthControlOk

`func (o *ApPortDetailsOpenApiVO) GetBandwidthControlOk() (*ApPortBandwidthControlOpenApiVO, bool)`

GetBandwidthControlOk returns a tuple with the BandwidthControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthControl

`func (o *ApPortDetailsOpenApiVO) SetBandwidthControl(v ApPortBandwidthControlOpenApiVO)`

SetBandwidthControl sets BandwidthControl field to given value.

### HasBandwidthControl

`func (o *ApPortDetailsOpenApiVO) HasBandwidthControl() bool`

HasBandwidthControl returns a boolean if a field has been set.

### GetPoeSetting

`func (o *ApPortDetailsOpenApiVO) GetPoeSetting() ApPortPoeSettingOpenApiVO`

GetPoeSetting returns the PoeSetting field if non-nil, zero value otherwise.

### GetPoeSettingOk

`func (o *ApPortDetailsOpenApiVO) GetPoeSettingOk() (*ApPortPoeSettingOpenApiVO, bool)`

GetPoeSettingOk returns a tuple with the PoeSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeSetting

`func (o *ApPortDetailsOpenApiVO) SetPoeSetting(v ApPortPoeSettingOpenApiVO)`

SetPoeSetting sets PoeSetting field to given value.

### HasPoeSetting

`func (o *ApPortDetailsOpenApiVO) HasPoeSetting() bool`

HasPoeSetting returns a boolean if a field has been set.

### GetPort

`func (o *ApPortDetailsOpenApiVO) GetPort() ApPortInfoOpenApiVO`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *ApPortDetailsOpenApiVO) GetPortOk() (*ApPortInfoOpenApiVO, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *ApPortDetailsOpenApiVO) SetPort(v ApPortInfoOpenApiVO)`

SetPort sets Port field to given value.

### HasPort

`func (o *ApPortDetailsOpenApiVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortEnableSetting

`func (o *ApPortDetailsOpenApiVO) GetPortEnableSetting() ApPortEnableSettingOpenApiVO`

GetPortEnableSetting returns the PortEnableSetting field if non-nil, zero value otherwise.

### GetPortEnableSettingOk

`func (o *ApPortDetailsOpenApiVO) GetPortEnableSettingOk() (*ApPortEnableSettingOpenApiVO, bool)`

GetPortEnableSettingOk returns a tuple with the PortEnableSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortEnableSetting

`func (o *ApPortDetailsOpenApiVO) SetPortEnableSetting(v ApPortEnableSettingOpenApiVO)`

SetPortEnableSetting sets PortEnableSetting field to given value.

### HasPortEnableSetting

`func (o *ApPortDetailsOpenApiVO) HasPortEnableSetting() bool`

HasPortEnableSetting returns a boolean if a field has been set.

### GetPortStatus

`func (o *ApPortDetailsOpenApiVO) GetPortStatus() ApPortStatusOpenApiVO`

GetPortStatus returns the PortStatus field if non-nil, zero value otherwise.

### GetPortStatusOk

`func (o *ApPortDetailsOpenApiVO) GetPortStatusOk() (*ApPortStatusOpenApiVO, bool)`

GetPortStatusOk returns a tuple with the PortStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortStatus

`func (o *ApPortDetailsOpenApiVO) SetPortStatus(v ApPortStatusOpenApiVO)`

SetPortStatus sets PortStatus field to given value.

### HasPortStatus

`func (o *ApPortDetailsOpenApiVO) HasPortStatus() bool`

HasPortStatus returns a boolean if a field has been set.

### GetVlanSetting

`func (o *ApPortDetailsOpenApiVO) GetVlanSetting() ApPortVlanSettingOpenApiVO`

GetVlanSetting returns the VlanSetting field if non-nil, zero value otherwise.

### GetVlanSettingOk

`func (o *ApPortDetailsOpenApiVO) GetVlanSettingOk() (*ApPortVlanSettingOpenApiVO, bool)`

GetVlanSettingOk returns a tuple with the VlanSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanSetting

`func (o *ApPortDetailsOpenApiVO) SetVlanSetting(v ApPortVlanSettingOpenApiVO)`

SetVlanSetting sets VlanSetting field to given value.

### HasVlanSetting

`func (o *ApPortDetailsOpenApiVO) HasVlanSetting() bool`

HasVlanSetting returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


