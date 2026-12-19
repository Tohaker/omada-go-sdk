# DeviceHealthDetailBatchVOApHealthDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChannelInterf** | Pointer to [**ChannelSubHealthInfoDetailVO**](ChannelSubHealthInfoDetailVO.md) | Channel interference rate health info and score | [optional] 
**ChannelUtil** | Pointer to [**ChannelSubHealthInfoDetailVO**](ChannelSubHealthInfoDetailVO.md) | Channel utilization rate health info and score | [optional] 
**Cpu** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | CPU health info and score. | [optional] 
**Incident** | Pointer to [**IncidentSubHealthInfoDetailVO**](IncidentSubHealthInfoDetailVO.md) | incident health info and score | [optional] 
**Mac** | Pointer to **string** | Device MAC address | [optional] 
**Memory** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | Memory health info and score | [optional] 
**Score** | Pointer to **int32** | Device health score. | [optional] 
**SupportedChannelInterf** | Pointer to [**ChannelInterferenceSubHealthDetailVO**](ChannelInterferenceSubHealthDetailVO.md) | Channel interference rate health info and score of supported channel | [optional] 
**SupportedChannelUtil** | Pointer to [**ChannelSubHealthInfoDetailVO**](ChannelSubHealthInfoDetailVO.md) | Channel utilization rate health info and score of supported channel | [optional] 
**Transmission** | Pointer to [**TransmissionSubHealthInfoDetailVO**](TransmissionSubHealthInfoDetailVO.md) | wireless transmission quality health info and score | [optional] 

## Methods

### NewDeviceHealthDetailBatchVOApHealthDetailVO

`func NewDeviceHealthDetailBatchVOApHealthDetailVO() *DeviceHealthDetailBatchVOApHealthDetailVO`

NewDeviceHealthDetailBatchVOApHealthDetailVO instantiates a new DeviceHealthDetailBatchVOApHealthDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceHealthDetailBatchVOApHealthDetailVOWithDefaults

`func NewDeviceHealthDetailBatchVOApHealthDetailVOWithDefaults() *DeviceHealthDetailBatchVOApHealthDetailVO`

NewDeviceHealthDetailBatchVOApHealthDetailVOWithDefaults instantiates a new DeviceHealthDetailBatchVOApHealthDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetChannelInterf() ChannelSubHealthInfoDetailVO`

GetChannelInterf returns the ChannelInterf field if non-nil, zero value otherwise.

### GetChannelInterfOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetChannelInterfOk() (*ChannelSubHealthInfoDetailVO, bool)`

GetChannelInterfOk returns a tuple with the ChannelInterf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetChannelInterf(v ChannelSubHealthInfoDetailVO)`

SetChannelInterf sets ChannelInterf field to given value.

### HasChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasChannelInterf() bool`

HasChannelInterf returns a boolean if a field has been set.

### GetChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetChannelUtil() ChannelSubHealthInfoDetailVO`

GetChannelUtil returns the ChannelUtil field if non-nil, zero value otherwise.

### GetChannelUtilOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetChannelUtilOk() (*ChannelSubHealthInfoDetailVO, bool)`

GetChannelUtilOk returns a tuple with the ChannelUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetChannelUtil(v ChannelSubHealthInfoDetailVO)`

SetChannelUtil sets ChannelUtil field to given value.

### HasChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasChannelUtil() bool`

HasChannelUtil returns a boolean if a field has been set.

### GetCpu

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetCpu() CommonSubHealthInfoDetailVO`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetCpuOk() (*CommonSubHealthInfoDetailVO, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetCpu(v CommonSubHealthInfoDetailVO)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasCpu() bool`

HasCpu returns a boolean if a field has been set.

### GetIncident

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetIncident() IncidentSubHealthInfoDetailVO`

GetIncident returns the Incident field if non-nil, zero value otherwise.

### GetIncidentOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetIncidentOk() (*IncidentSubHealthInfoDetailVO, bool)`

GetIncidentOk returns a tuple with the Incident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncident

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetIncident(v IncidentSubHealthInfoDetailVO)`

SetIncident sets Incident field to given value.

### HasIncident

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasIncident() bool`

HasIncident returns a boolean if a field has been set.

### GetMac

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMemory

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetMemory() CommonSubHealthInfoDetailVO`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetMemoryOk() (*CommonSubHealthInfoDetailVO, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetMemory(v CommonSubHealthInfoDetailVO)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasMemory() bool`

HasMemory returns a boolean if a field has been set.

### GetScore

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetSupportedChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetSupportedChannelInterf() ChannelInterferenceSubHealthDetailVO`

GetSupportedChannelInterf returns the SupportedChannelInterf field if non-nil, zero value otherwise.

### GetSupportedChannelInterfOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetSupportedChannelInterfOk() (*ChannelInterferenceSubHealthDetailVO, bool)`

GetSupportedChannelInterfOk returns a tuple with the SupportedChannelInterf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportedChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetSupportedChannelInterf(v ChannelInterferenceSubHealthDetailVO)`

SetSupportedChannelInterf sets SupportedChannelInterf field to given value.

### HasSupportedChannelInterf

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasSupportedChannelInterf() bool`

HasSupportedChannelInterf returns a boolean if a field has been set.

### GetSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetSupportedChannelUtil() ChannelSubHealthInfoDetailVO`

GetSupportedChannelUtil returns the SupportedChannelUtil field if non-nil, zero value otherwise.

### GetSupportedChannelUtilOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetSupportedChannelUtilOk() (*ChannelSubHealthInfoDetailVO, bool)`

GetSupportedChannelUtilOk returns a tuple with the SupportedChannelUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetSupportedChannelUtil(v ChannelSubHealthInfoDetailVO)`

SetSupportedChannelUtil sets SupportedChannelUtil field to given value.

### HasSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasSupportedChannelUtil() bool`

HasSupportedChannelUtil returns a boolean if a field has been set.

### GetTransmission

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetTransmission() TransmissionSubHealthInfoDetailVO`

GetTransmission returns the Transmission field if non-nil, zero value otherwise.

### GetTransmissionOk

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) GetTransmissionOk() (*TransmissionSubHealthInfoDetailVO, bool)`

GetTransmissionOk returns a tuple with the Transmission field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransmission

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) SetTransmission(v TransmissionSubHealthInfoDetailVO)`

SetTransmission sets Transmission field to given value.

### HasTransmission

`func (o *DeviceHealthDetailBatchVOApHealthDetailVO) HasTransmission() bool`

HasTransmission returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


