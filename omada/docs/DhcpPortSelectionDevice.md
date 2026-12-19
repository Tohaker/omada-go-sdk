# DhcpPortSelectionDevice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Impbs** | Pointer to [**[]ImpbVO**](ImpbVO.md) | The impbs selected. | [optional] 
**Mac** | Pointer to **string** | The mac of the general device. This parameter is required when the device is used as a standalone unit. | [optional] 
**Ports** | Pointer to [**[]PortVO**](PortVO.md) | The ports selected. | [optional] 
**StackId** | Pointer to **string** | The stackId of the stack device. This parameter is required when the device is in a stack group. | [optional] 

## Methods

### NewDhcpPortSelectionDevice

`func NewDhcpPortSelectionDevice() *DhcpPortSelectionDevice`

NewDhcpPortSelectionDevice instantiates a new DhcpPortSelectionDevice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDhcpPortSelectionDeviceWithDefaults

`func NewDhcpPortSelectionDeviceWithDefaults() *DhcpPortSelectionDevice`

NewDhcpPortSelectionDeviceWithDefaults instantiates a new DhcpPortSelectionDevice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImpbs

`func (o *DhcpPortSelectionDevice) GetImpbs() []ImpbVO`

GetImpbs returns the Impbs field if non-nil, zero value otherwise.

### GetImpbsOk

`func (o *DhcpPortSelectionDevice) GetImpbsOk() (*[]ImpbVO, bool)`

GetImpbsOk returns a tuple with the Impbs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpbs

`func (o *DhcpPortSelectionDevice) SetImpbs(v []ImpbVO)`

SetImpbs sets Impbs field to given value.

### HasImpbs

`func (o *DhcpPortSelectionDevice) HasImpbs() bool`

HasImpbs returns a boolean if a field has been set.

### GetMac

`func (o *DhcpPortSelectionDevice) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DhcpPortSelectionDevice) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DhcpPortSelectionDevice) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DhcpPortSelectionDevice) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetPorts

`func (o *DhcpPortSelectionDevice) GetPorts() []PortVO`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *DhcpPortSelectionDevice) GetPortsOk() (*[]PortVO, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *DhcpPortSelectionDevice) SetPorts(v []PortVO)`

SetPorts sets Ports field to given value.

### HasPorts

`func (o *DhcpPortSelectionDevice) HasPorts() bool`

HasPorts returns a boolean if a field has been set.

### GetStackId

`func (o *DhcpPortSelectionDevice) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *DhcpPortSelectionDevice) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *DhcpPortSelectionDevice) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *DhcpPortSelectionDevice) HasStackId() bool`

HasStackId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


