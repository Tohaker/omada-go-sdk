# OswInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadRate** | Pointer to **int64** | Switch uplink download rate, in bit/s. Null when unknown. | [optional] 
**OswPortsSettings** | Pointer to [**[]OswPortsSettingCountersVO**](OswPortsSettingCountersVO.md) | Switch port real-time performance and PoE statistics. | [optional] 
**PoeRemain** | Pointer to **float64** | PoE remaining power. unit: W | [optional] 
**PoeTotalPower** | Pointer to **float64** | PoE Total Power. unit: W | [optional] 
**PoeVoltage** | Pointer to **float64** | PoE Voltage. unit: V | [optional] 
**UploadRate** | Pointer to **int64** | Switch uplink upload rate, in bit/s. Null when unknown. | [optional] 

## Methods

### NewOswInfoOpenApiVO

`func NewOswInfoOpenApiVO() *OswInfoOpenApiVO`

NewOswInfoOpenApiVO instantiates a new OswInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInfoOpenApiVOWithDefaults

`func NewOswInfoOpenApiVOWithDefaults() *OswInfoOpenApiVO`

NewOswInfoOpenApiVOWithDefaults instantiates a new OswInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadRate

`func (o *OswInfoOpenApiVO) GetDownloadRate() int64`

GetDownloadRate returns the DownloadRate field if non-nil, zero value otherwise.

### GetDownloadRateOk

`func (o *OswInfoOpenApiVO) GetDownloadRateOk() (*int64, bool)`

GetDownloadRateOk returns a tuple with the DownloadRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadRate

`func (o *OswInfoOpenApiVO) SetDownloadRate(v int64)`

SetDownloadRate sets DownloadRate field to given value.

### HasDownloadRate

`func (o *OswInfoOpenApiVO) HasDownloadRate() bool`

HasDownloadRate returns a boolean if a field has been set.

### GetOswPortsSettings

`func (o *OswInfoOpenApiVO) GetOswPortsSettings() []OswPortsSettingCountersVO`

GetOswPortsSettings returns the OswPortsSettings field if non-nil, zero value otherwise.

### GetOswPortsSettingsOk

`func (o *OswInfoOpenApiVO) GetOswPortsSettingsOk() (*[]OswPortsSettingCountersVO, bool)`

GetOswPortsSettingsOk returns a tuple with the OswPortsSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOswPortsSettings

`func (o *OswInfoOpenApiVO) SetOswPortsSettings(v []OswPortsSettingCountersVO)`

SetOswPortsSettings sets OswPortsSettings field to given value.

### HasOswPortsSettings

`func (o *OswInfoOpenApiVO) HasOswPortsSettings() bool`

HasOswPortsSettings returns a boolean if a field has been set.

### GetPoeRemain

`func (o *OswInfoOpenApiVO) GetPoeRemain() float64`

GetPoeRemain returns the PoeRemain field if non-nil, zero value otherwise.

### GetPoeRemainOk

`func (o *OswInfoOpenApiVO) GetPoeRemainOk() (*float64, bool)`

GetPoeRemainOk returns a tuple with the PoeRemain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeRemain

`func (o *OswInfoOpenApiVO) SetPoeRemain(v float64)`

SetPoeRemain sets PoeRemain field to given value.

### HasPoeRemain

`func (o *OswInfoOpenApiVO) HasPoeRemain() bool`

HasPoeRemain returns a boolean if a field has been set.

### GetPoeTotalPower

`func (o *OswInfoOpenApiVO) GetPoeTotalPower() float64`

GetPoeTotalPower returns the PoeTotalPower field if non-nil, zero value otherwise.

### GetPoeTotalPowerOk

`func (o *OswInfoOpenApiVO) GetPoeTotalPowerOk() (*float64, bool)`

GetPoeTotalPowerOk returns a tuple with the PoeTotalPower field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeTotalPower

`func (o *OswInfoOpenApiVO) SetPoeTotalPower(v float64)`

SetPoeTotalPower sets PoeTotalPower field to given value.

### HasPoeTotalPower

`func (o *OswInfoOpenApiVO) HasPoeTotalPower() bool`

HasPoeTotalPower returns a boolean if a field has been set.

### GetPoeVoltage

`func (o *OswInfoOpenApiVO) GetPoeVoltage() float64`

GetPoeVoltage returns the PoeVoltage field if non-nil, zero value otherwise.

### GetPoeVoltageOk

`func (o *OswInfoOpenApiVO) GetPoeVoltageOk() (*float64, bool)`

GetPoeVoltageOk returns a tuple with the PoeVoltage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeVoltage

`func (o *OswInfoOpenApiVO) SetPoeVoltage(v float64)`

SetPoeVoltage sets PoeVoltage field to given value.

### HasPoeVoltage

`func (o *OswInfoOpenApiVO) HasPoeVoltage() bool`

HasPoeVoltage returns a boolean if a field has been set.

### GetUploadRate

`func (o *OswInfoOpenApiVO) GetUploadRate() int64`

GetUploadRate returns the UploadRate field if non-nil, zero value otherwise.

### GetUploadRateOk

`func (o *OswInfoOpenApiVO) GetUploadRateOk() (*int64, bool)`

GetUploadRateOk returns a tuple with the UploadRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadRate

`func (o *OswInfoOpenApiVO) SetUploadRate(v int64)`

SetUploadRate sets UploadRate field to given value.

### HasUploadRate

`func (o *OswInfoOpenApiVO) HasUploadRate() bool`

HasUploadRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


