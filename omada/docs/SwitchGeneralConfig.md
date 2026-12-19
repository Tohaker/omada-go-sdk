# SwitchGeneralConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BluetoothEnable** | Pointer to **bool** | Whether to enable Bluetooth. Default is true. | [optional] 
**DisableHwReset** | Pointer to **bool** | Whether to disable the hardware reset button. Default is false. | [optional] 
**Jumbo** | Pointer to **int32** | Required only when jumboFollowSite &#x3D; false. Range: 1518–9216. | [optional] 
**JumboFollowSite** | Pointer to **bool** | Whether jumbo setting follows site setting. When false, jumbo is required. | [optional] 
**LagHashAlg** | Pointer to **int32** | Required only when lagHashAlgFollowSite &#x3D; false. It should be a value as follows: 0: SRC MAC; 1: DST MAC; 2: SRC MAC + DST MAC; 3: SRC IP; 4: DST IP; 5: SRC IP + DST IP | [optional] 
**LagHashAlgFollowSite** | Pointer to **bool** | Whether lag hash algorithm setting follows site setting. When false, lagHashAlg is required. | [optional] 
**LedSetting** | Pointer to **int32** | Led setting should be a value as follows: 0:off; 1:on; 2:Use Site Settings | [optional] 
**Location** | Pointer to [**DeviceLocationDetailVO**](DeviceLocationDetailVO.md) | Device location. Longitude and latitude should be both set or both empty, with at most 13 decimal places. | [optional] 
**Name** | Pointer to **string** | Device name should contain 1 to 128 characters. It cannot start with +, -, @ or &#x3D;, cannot start or end with spaces, and cannot contain ? or \&quot;. | [optional] 
**Sdm** | Pointer to [**OswSdmTemplateVO**](OswSdmTemplateVO.md) | Sdm template | [optional] 
**Snmp** | Pointer to [**OswSnmpOpenApiVO**](OswSnmpOpenApiVO.md) | SNMP setting | [optional] 
**TagIds** | Pointer to **[]string** | Tag IDs | [optional] 

## Methods

### NewSwitchGeneralConfig

`func NewSwitchGeneralConfig() *SwitchGeneralConfig`

NewSwitchGeneralConfig instantiates a new SwitchGeneralConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSwitchGeneralConfigWithDefaults

`func NewSwitchGeneralConfigWithDefaults() *SwitchGeneralConfig`

NewSwitchGeneralConfigWithDefaults instantiates a new SwitchGeneralConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBluetoothEnable

`func (o *SwitchGeneralConfig) GetBluetoothEnable() bool`

GetBluetoothEnable returns the BluetoothEnable field if non-nil, zero value otherwise.

### GetBluetoothEnableOk

`func (o *SwitchGeneralConfig) GetBluetoothEnableOk() (*bool, bool)`

GetBluetoothEnableOk returns a tuple with the BluetoothEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBluetoothEnable

`func (o *SwitchGeneralConfig) SetBluetoothEnable(v bool)`

SetBluetoothEnable sets BluetoothEnable field to given value.

### HasBluetoothEnable

`func (o *SwitchGeneralConfig) HasBluetoothEnable() bool`

HasBluetoothEnable returns a boolean if a field has been set.

### GetDisableHwReset

`func (o *SwitchGeneralConfig) GetDisableHwReset() bool`

GetDisableHwReset returns the DisableHwReset field if non-nil, zero value otherwise.

### GetDisableHwResetOk

`func (o *SwitchGeneralConfig) GetDisableHwResetOk() (*bool, bool)`

GetDisableHwResetOk returns a tuple with the DisableHwReset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableHwReset

`func (o *SwitchGeneralConfig) SetDisableHwReset(v bool)`

SetDisableHwReset sets DisableHwReset field to given value.

### HasDisableHwReset

`func (o *SwitchGeneralConfig) HasDisableHwReset() bool`

HasDisableHwReset returns a boolean if a field has been set.

### GetJumbo

`func (o *SwitchGeneralConfig) GetJumbo() int32`

GetJumbo returns the Jumbo field if non-nil, zero value otherwise.

### GetJumboOk

`func (o *SwitchGeneralConfig) GetJumboOk() (*int32, bool)`

GetJumboOk returns a tuple with the Jumbo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJumbo

`func (o *SwitchGeneralConfig) SetJumbo(v int32)`

SetJumbo sets Jumbo field to given value.

### HasJumbo

`func (o *SwitchGeneralConfig) HasJumbo() bool`

HasJumbo returns a boolean if a field has been set.

### GetJumboFollowSite

`func (o *SwitchGeneralConfig) GetJumboFollowSite() bool`

GetJumboFollowSite returns the JumboFollowSite field if non-nil, zero value otherwise.

### GetJumboFollowSiteOk

`func (o *SwitchGeneralConfig) GetJumboFollowSiteOk() (*bool, bool)`

GetJumboFollowSiteOk returns a tuple with the JumboFollowSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJumboFollowSite

`func (o *SwitchGeneralConfig) SetJumboFollowSite(v bool)`

SetJumboFollowSite sets JumboFollowSite field to given value.

### HasJumboFollowSite

`func (o *SwitchGeneralConfig) HasJumboFollowSite() bool`

HasJumboFollowSite returns a boolean if a field has been set.

### GetLagHashAlg

`func (o *SwitchGeneralConfig) GetLagHashAlg() int32`

GetLagHashAlg returns the LagHashAlg field if non-nil, zero value otherwise.

### GetLagHashAlgOk

`func (o *SwitchGeneralConfig) GetLagHashAlgOk() (*int32, bool)`

GetLagHashAlgOk returns a tuple with the LagHashAlg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagHashAlg

`func (o *SwitchGeneralConfig) SetLagHashAlg(v int32)`

SetLagHashAlg sets LagHashAlg field to given value.

### HasLagHashAlg

`func (o *SwitchGeneralConfig) HasLagHashAlg() bool`

HasLagHashAlg returns a boolean if a field has been set.

### GetLagHashAlgFollowSite

`func (o *SwitchGeneralConfig) GetLagHashAlgFollowSite() bool`

GetLagHashAlgFollowSite returns the LagHashAlgFollowSite field if non-nil, zero value otherwise.

### GetLagHashAlgFollowSiteOk

`func (o *SwitchGeneralConfig) GetLagHashAlgFollowSiteOk() (*bool, bool)`

GetLagHashAlgFollowSiteOk returns a tuple with the LagHashAlgFollowSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagHashAlgFollowSite

`func (o *SwitchGeneralConfig) SetLagHashAlgFollowSite(v bool)`

SetLagHashAlgFollowSite sets LagHashAlgFollowSite field to given value.

### HasLagHashAlgFollowSite

`func (o *SwitchGeneralConfig) HasLagHashAlgFollowSite() bool`

HasLagHashAlgFollowSite returns a boolean if a field has been set.

### GetLedSetting

`func (o *SwitchGeneralConfig) GetLedSetting() int32`

GetLedSetting returns the LedSetting field if non-nil, zero value otherwise.

### GetLedSettingOk

`func (o *SwitchGeneralConfig) GetLedSettingOk() (*int32, bool)`

GetLedSettingOk returns a tuple with the LedSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLedSetting

`func (o *SwitchGeneralConfig) SetLedSetting(v int32)`

SetLedSetting sets LedSetting field to given value.

### HasLedSetting

`func (o *SwitchGeneralConfig) HasLedSetting() bool`

HasLedSetting returns a boolean if a field has been set.

### GetLocation

`func (o *SwitchGeneralConfig) GetLocation() DeviceLocationDetailVO`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SwitchGeneralConfig) GetLocationOk() (*DeviceLocationDetailVO, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SwitchGeneralConfig) SetLocation(v DeviceLocationDetailVO)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *SwitchGeneralConfig) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetName

`func (o *SwitchGeneralConfig) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SwitchGeneralConfig) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SwitchGeneralConfig) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SwitchGeneralConfig) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSdm

`func (o *SwitchGeneralConfig) GetSdm() OswSdmTemplateVO`

GetSdm returns the Sdm field if non-nil, zero value otherwise.

### GetSdmOk

`func (o *SwitchGeneralConfig) GetSdmOk() (*OswSdmTemplateVO, bool)`

GetSdmOk returns a tuple with the Sdm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSdm

`func (o *SwitchGeneralConfig) SetSdm(v OswSdmTemplateVO)`

SetSdm sets Sdm field to given value.

### HasSdm

`func (o *SwitchGeneralConfig) HasSdm() bool`

HasSdm returns a boolean if a field has been set.

### GetSnmp

`func (o *SwitchGeneralConfig) GetSnmp() OswSnmpOpenApiVO`

GetSnmp returns the Snmp field if non-nil, zero value otherwise.

### GetSnmpOk

`func (o *SwitchGeneralConfig) GetSnmpOk() (*OswSnmpOpenApiVO, bool)`

GetSnmpOk returns a tuple with the Snmp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnmp

`func (o *SwitchGeneralConfig) SetSnmp(v OswSnmpOpenApiVO)`

SetSnmp sets Snmp field to given value.

### HasSnmp

`func (o *SwitchGeneralConfig) HasSnmp() bool`

HasSnmp returns a boolean if a field has been set.

### GetTagIds

`func (o *SwitchGeneralConfig) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *SwitchGeneralConfig) GetTagIdsOk() (*[]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *SwitchGeneralConfig) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *SwitchGeneralConfig) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


