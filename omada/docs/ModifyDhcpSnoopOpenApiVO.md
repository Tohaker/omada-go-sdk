# ModifyDhcpSnoopOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ports** | [**[]PortVO**](PortVO.md) | The ports selected. | 

## Methods

### NewModifyDhcpSnoopOpenApiVO

`func NewModifyDhcpSnoopOpenApiVO(ports []PortVO, ) *ModifyDhcpSnoopOpenApiVO`

NewModifyDhcpSnoopOpenApiVO instantiates a new ModifyDhcpSnoopOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModifyDhcpSnoopOpenApiVOWithDefaults

`func NewModifyDhcpSnoopOpenApiVOWithDefaults() *ModifyDhcpSnoopOpenApiVO`

NewModifyDhcpSnoopOpenApiVOWithDefaults instantiates a new ModifyDhcpSnoopOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPorts

`func (o *ModifyDhcpSnoopOpenApiVO) GetPorts() []PortVO`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *ModifyDhcpSnoopOpenApiVO) GetPortsOk() (*[]PortVO, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *ModifyDhcpSnoopOpenApiVO) SetPorts(v []PortVO)`

SetPorts sets Ports field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


