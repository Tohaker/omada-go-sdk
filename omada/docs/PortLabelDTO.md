# PortLabelDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | Pointer to **string** | Port label category, such as an LLDP or third-party label type. | [optional] 
**Value** | Pointer to **string** | Port label value corresponding to the label category. | [optional] 

## Methods

### NewPortLabelDTO

`func NewPortLabelDTO() *PortLabelDTO`

NewPortLabelDTO instantiates a new PortLabelDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortLabelDTOWithDefaults

`func NewPortLabelDTOWithDefaults() *PortLabelDTO`

NewPortLabelDTOWithDefaults instantiates a new PortLabelDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *PortLabelDTO) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *PortLabelDTO) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *PortLabelDTO) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *PortLabelDTO) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetValue

`func (o *PortLabelDTO) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *PortLabelDTO) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *PortLabelDTO) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *PortLabelDTO) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


