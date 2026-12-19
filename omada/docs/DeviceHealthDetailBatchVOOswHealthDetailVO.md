# DeviceHealthDetailBatchVOOswHealthDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cpu** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | CPU health info and score. | [optional] 
**ErrorFrame** | Pointer to [**FloatSubHealthInfoDetailVO**](FloatSubHealthInfoDetailVO.md) | Error frame health info and score | [optional] 
**Incident** | Pointer to [**IncidentSubHealthInfoDetailVO**](IncidentSubHealthInfoDetailVO.md) | incident health info and score | [optional] 
**LinkError** | Pointer to [**LinkErrorHealthInfoDetailVO**](LinkErrorHealthInfoDetailVO.md) | Port link error info and score | [optional] 
**Mac** | Pointer to **string** | Device MAC address | [optional] 
**Memory** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | Memory health info and score | [optional] 
**PacketLoss** | Pointer to [**FloatSubHealthInfoDetailVO**](FloatSubHealthInfoDetailVO.md) | Packet loss health info and score | [optional] 
**Score** | Pointer to **int32** | Device health score. | [optional] 
**Temperature** | Pointer to [**CommonSubHealthInfoDetailVO**](CommonSubHealthInfoDetailVO.md) | Temperature health info and score | [optional] 

## Methods

### NewDeviceHealthDetailBatchVOOswHealthDetailVO

`func NewDeviceHealthDetailBatchVOOswHealthDetailVO() *DeviceHealthDetailBatchVOOswHealthDetailVO`

NewDeviceHealthDetailBatchVOOswHealthDetailVO instantiates a new DeviceHealthDetailBatchVOOswHealthDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceHealthDetailBatchVOOswHealthDetailVOWithDefaults

`func NewDeviceHealthDetailBatchVOOswHealthDetailVOWithDefaults() *DeviceHealthDetailBatchVOOswHealthDetailVO`

NewDeviceHealthDetailBatchVOOswHealthDetailVOWithDefaults instantiates a new DeviceHealthDetailBatchVOOswHealthDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCpu

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetCpu() CommonSubHealthInfoDetailVO`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetCpuOk() (*CommonSubHealthInfoDetailVO, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetCpu(v CommonSubHealthInfoDetailVO)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasCpu() bool`

HasCpu returns a boolean if a field has been set.

### GetErrorFrame

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetErrorFrame() FloatSubHealthInfoDetailVO`

GetErrorFrame returns the ErrorFrame field if non-nil, zero value otherwise.

### GetErrorFrameOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetErrorFrameOk() (*FloatSubHealthInfoDetailVO, bool)`

GetErrorFrameOk returns a tuple with the ErrorFrame field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorFrame

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetErrorFrame(v FloatSubHealthInfoDetailVO)`

SetErrorFrame sets ErrorFrame field to given value.

### HasErrorFrame

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasErrorFrame() bool`

HasErrorFrame returns a boolean if a field has been set.

### GetIncident

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetIncident() IncidentSubHealthInfoDetailVO`

GetIncident returns the Incident field if non-nil, zero value otherwise.

### GetIncidentOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetIncidentOk() (*IncidentSubHealthInfoDetailVO, bool)`

GetIncidentOk returns a tuple with the Incident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncident

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetIncident(v IncidentSubHealthInfoDetailVO)`

SetIncident sets Incident field to given value.

### HasIncident

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasIncident() bool`

HasIncident returns a boolean if a field has been set.

### GetLinkError

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetLinkError() LinkErrorHealthInfoDetailVO`

GetLinkError returns the LinkError field if non-nil, zero value otherwise.

### GetLinkErrorOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetLinkErrorOk() (*LinkErrorHealthInfoDetailVO, bool)`

GetLinkErrorOk returns a tuple with the LinkError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkError

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetLinkError(v LinkErrorHealthInfoDetailVO)`

SetLinkError sets LinkError field to given value.

### HasLinkError

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasLinkError() bool`

HasLinkError returns a boolean if a field has been set.

### GetMac

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMemory

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetMemory() CommonSubHealthInfoDetailVO`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetMemoryOk() (*CommonSubHealthInfoDetailVO, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetMemory(v CommonSubHealthInfoDetailVO)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasMemory() bool`

HasMemory returns a boolean if a field has been set.

### GetPacketLoss

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetPacketLoss() FloatSubHealthInfoDetailVO`

GetPacketLoss returns the PacketLoss field if non-nil, zero value otherwise.

### GetPacketLossOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetPacketLossOk() (*FloatSubHealthInfoDetailVO, bool)`

GetPacketLossOk returns a tuple with the PacketLoss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketLoss

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetPacketLoss(v FloatSubHealthInfoDetailVO)`

SetPacketLoss sets PacketLoss field to given value.

### HasPacketLoss

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasPacketLoss() bool`

HasPacketLoss returns a boolean if a field has been set.

### GetScore

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetTemperature

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetTemperature() CommonSubHealthInfoDetailVO`

GetTemperature returns the Temperature field if non-nil, zero value otherwise.

### GetTemperatureOk

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) GetTemperatureOk() (*CommonSubHealthInfoDetailVO, bool)`

GetTemperatureOk returns a tuple with the Temperature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemperature

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) SetTemperature(v CommonSubHealthInfoDetailVO)`

SetTemperature sets Temperature field to given value.

### HasTemperature

`func (o *DeviceHealthDetailBatchVOOswHealthDetailVO) HasTemperature() bool`

HasTemperature returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


