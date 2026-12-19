# DeviceHealthDetailBatchVOOsgHealthDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChannelUtil** | Pointer to [**ChannelSubHealthInfoDetailVO**](ChannelSubHealthInfoDetailVO.md) | Channel utilization rate health info and score | [optional] 
**Cpu** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | CPU health info and score. | [optional] 
**Incident** | Pointer to [**IncidentSubHealthInfoDetailVO**](IncidentSubHealthInfoDetailVO.md) | incident health info and score | [optional] 
**LinkError** | Pointer to [**LinkErrorHealthInfoDetailVO**](LinkErrorHealthInfoDetailVO.md) | Link error info and score | [optional] 
**Mac** | Pointer to **string** | Device MAC address | [optional] 
**Memory** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | Memory health info and score | [optional] 
**Score** | Pointer to **int32** | Device health score. | [optional] 
**SupportedChannelUtil** | Pointer to [**ChannelSubHealthInfoDetailVO**](ChannelSubHealthInfoDetailVO.md) | Channel utilization rate health info and score of supported channel, exists only when the device is a wireless router | [optional] 
**Temperature** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | Temperature health info and score | [optional] 
**Transmission** | Pointer to [**TransmissionSubHealthInfoDetailVO**](TransmissionSubHealthInfoDetailVO.md) | wireless transmission quality health info and score | [optional] 
**WanLatency** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | WAN latency health info and score | [optional] 
**WanStatus** | Pointer to [**WanSubHealthInfoDetailVO**](WanSubHealthInfoDetailVO.md) | WAN health info and score | [optional] 

## Methods

### NewDeviceHealthDetailBatchVOOsgHealthDetailVO

`func NewDeviceHealthDetailBatchVOOsgHealthDetailVO() *DeviceHealthDetailBatchVOOsgHealthDetailVO`

NewDeviceHealthDetailBatchVOOsgHealthDetailVO instantiates a new DeviceHealthDetailBatchVOOsgHealthDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceHealthDetailBatchVOOsgHealthDetailVOWithDefaults

`func NewDeviceHealthDetailBatchVOOsgHealthDetailVOWithDefaults() *DeviceHealthDetailBatchVOOsgHealthDetailVO`

NewDeviceHealthDetailBatchVOOsgHealthDetailVOWithDefaults instantiates a new DeviceHealthDetailBatchVOOsgHealthDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetChannelUtil() ChannelSubHealthInfoDetailVO`

GetChannelUtil returns the ChannelUtil field if non-nil, zero value otherwise.

### GetChannelUtilOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetChannelUtilOk() (*ChannelSubHealthInfoDetailVO, bool)`

GetChannelUtilOk returns a tuple with the ChannelUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetChannelUtil(v ChannelSubHealthInfoDetailVO)`

SetChannelUtil sets ChannelUtil field to given value.

### HasChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasChannelUtil() bool`

HasChannelUtil returns a boolean if a field has been set.

### GetCpu

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetCpu() CommonSubHealthInfoDetailVO`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetCpuOk() (*CommonSubHealthInfoDetailVO, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetCpu(v CommonSubHealthInfoDetailVO)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasCpu() bool`

HasCpu returns a boolean if a field has been set.

### GetIncident

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetIncident() IncidentSubHealthInfoDetailVO`

GetIncident returns the Incident field if non-nil, zero value otherwise.

### GetIncidentOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetIncidentOk() (*IncidentSubHealthInfoDetailVO, bool)`

GetIncidentOk returns a tuple with the Incident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncident

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetIncident(v IncidentSubHealthInfoDetailVO)`

SetIncident sets Incident field to given value.

### HasIncident

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasIncident() bool`

HasIncident returns a boolean if a field has been set.

### GetLinkError

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetLinkError() LinkErrorHealthInfoDetailVO`

GetLinkError returns the LinkError field if non-nil, zero value otherwise.

### GetLinkErrorOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetLinkErrorOk() (*LinkErrorHealthInfoDetailVO, bool)`

GetLinkErrorOk returns a tuple with the LinkError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkError

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetLinkError(v LinkErrorHealthInfoDetailVO)`

SetLinkError sets LinkError field to given value.

### HasLinkError

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasLinkError() bool`

HasLinkError returns a boolean if a field has been set.

### GetMac

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMemory

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetMemory() CommonSubHealthInfoDetailVO`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetMemoryOk() (*CommonSubHealthInfoDetailVO, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetMemory(v CommonSubHealthInfoDetailVO)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasMemory() bool`

HasMemory returns a boolean if a field has been set.

### GetScore

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetSupportedChannelUtil() ChannelSubHealthInfoDetailVO`

GetSupportedChannelUtil returns the SupportedChannelUtil field if non-nil, zero value otherwise.

### GetSupportedChannelUtilOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetSupportedChannelUtilOk() (*ChannelSubHealthInfoDetailVO, bool)`

GetSupportedChannelUtilOk returns a tuple with the SupportedChannelUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetSupportedChannelUtil(v ChannelSubHealthInfoDetailVO)`

SetSupportedChannelUtil sets SupportedChannelUtil field to given value.

### HasSupportedChannelUtil

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasSupportedChannelUtil() bool`

HasSupportedChannelUtil returns a boolean if a field has been set.

### GetTemperature

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetTemperature() CommonSubHealthInfoDetailVO`

GetTemperature returns the Temperature field if non-nil, zero value otherwise.

### GetTemperatureOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetTemperatureOk() (*CommonSubHealthInfoDetailVO, bool)`

GetTemperatureOk returns a tuple with the Temperature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemperature

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetTemperature(v CommonSubHealthInfoDetailVO)`

SetTemperature sets Temperature field to given value.

### HasTemperature

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasTemperature() bool`

HasTemperature returns a boolean if a field has been set.

### GetTransmission

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetTransmission() TransmissionSubHealthInfoDetailVO`

GetTransmission returns the Transmission field if non-nil, zero value otherwise.

### GetTransmissionOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetTransmissionOk() (*TransmissionSubHealthInfoDetailVO, bool)`

GetTransmissionOk returns a tuple with the Transmission field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransmission

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetTransmission(v TransmissionSubHealthInfoDetailVO)`

SetTransmission sets Transmission field to given value.

### HasTransmission

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasTransmission() bool`

HasTransmission returns a boolean if a field has been set.

### GetWanLatency

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetWanLatency() CommonSubHealthInfoDetailVO`

GetWanLatency returns the WanLatency field if non-nil, zero value otherwise.

### GetWanLatencyOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetWanLatencyOk() (*CommonSubHealthInfoDetailVO, bool)`

GetWanLatencyOk returns a tuple with the WanLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanLatency

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetWanLatency(v CommonSubHealthInfoDetailVO)`

SetWanLatency sets WanLatency field to given value.

### HasWanLatency

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasWanLatency() bool`

HasWanLatency returns a boolean if a field has been set.

### GetWanStatus

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetWanStatus() WanSubHealthInfoDetailVO`

GetWanStatus returns the WanStatus field if non-nil, zero value otherwise.

### GetWanStatusOk

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) GetWanStatusOk() (*WanSubHealthInfoDetailVO, bool)`

GetWanStatusOk returns a tuple with the WanStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanStatus

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) SetWanStatus(v WanSubHealthInfoDetailVO)`

SetWanStatus sets WanStatus field to given value.

### HasWanStatus

`func (o *DeviceHealthDetailBatchVOOsgHealthDetailVO) HasWanStatus() bool`

HasWanStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


