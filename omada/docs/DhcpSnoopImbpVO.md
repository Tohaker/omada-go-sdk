# DhcpSnoopImbpVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mac** | Pointer to **string** | The mac of the general device. This parameter is required when the device is a standalone unit. | [optional] 
**Ports** | [**[]PortVO**](PortVO.md) | The ports selected. | 
**StackId** | Pointer to **string** | The stack of the stack device. This parameter is required when the device is in a stack group. | [optional] 

## Methods

### NewDhcpSnoopImbpVO

`func NewDhcpSnoopImbpVO(ports []PortVO, ) *DhcpSnoopImbpVO`

NewDhcpSnoopImbpVO instantiates a new DhcpSnoopImbpVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDhcpSnoopImbpVOWithDefaults

`func NewDhcpSnoopImbpVOWithDefaults() *DhcpSnoopImbpVO`

NewDhcpSnoopImbpVOWithDefaults instantiates a new DhcpSnoopImbpVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMac

`func (o *DhcpSnoopImbpVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DhcpSnoopImbpVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DhcpSnoopImbpVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DhcpSnoopImbpVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetPorts

`func (o *DhcpSnoopImbpVO) GetPorts() []PortVO`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *DhcpSnoopImbpVO) GetPortsOk() (*[]PortVO, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *DhcpSnoopImbpVO) SetPorts(v []PortVO)`

SetPorts sets Ports field to given value.


### GetStackId

`func (o *DhcpSnoopImbpVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *DhcpSnoopImbpVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *DhcpSnoopImbpVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *DhcpSnoopImbpVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


