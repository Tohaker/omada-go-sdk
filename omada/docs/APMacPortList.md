# APMacPortList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApMac** | Pointer to **string** | AP MAC address | [optional] 
**Ports** | Pointer to [**[]ApPortDetailsOpenApiVO**](ApPortDetailsOpenApiVO.md) | AP port list | [optional] 

## Methods

### NewAPMacPortList

`func NewAPMacPortList() *APMacPortList`

NewAPMacPortList instantiates a new APMacPortList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPMacPortListWithDefaults

`func NewAPMacPortListWithDefaults() *APMacPortList`

NewAPMacPortListWithDefaults instantiates a new APMacPortList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApMac

`func (o *APMacPortList) GetApMac() string`

GetApMac returns the ApMac field if non-nil, zero value otherwise.

### GetApMacOk

`func (o *APMacPortList) GetApMacOk() (*string, bool)`

GetApMacOk returns a tuple with the ApMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApMac

`func (o *APMacPortList) SetApMac(v string)`

SetApMac sets ApMac field to given value.

### HasApMac

`func (o *APMacPortList) HasApMac() bool`

HasApMac returns a boolean if a field has been set.

### GetPorts

`func (o *APMacPortList) GetPorts() []ApPortDetailsOpenApiVO`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *APMacPortList) GetPortsOk() (*[]ApPortDetailsOpenApiVO, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *APMacPortList) SetPorts(v []ApPortDetailsOpenApiVO)`

SetPorts sets Ports field to given value.

### HasPorts

`func (o *APMacPortList) HasPorts() bool`

HasPorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


