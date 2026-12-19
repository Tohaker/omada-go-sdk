# OswPortLayoutCoordinateVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HorizontalSpace** | Pointer to **int32** | The horizontal spacing of adjacent horizontal ports.1 represents has space,0 or null represents no space. | [optional] 
**IsCombo** | Pointer to **bool** | Validate whether the port is combo port. | [optional] 
**Port** | Pointer to **int32** | The id of the device port. | [optional] 
**PortType** | Pointer to **int32** | The type of port .1 represents the electrical port, 0 represents optical port. | [optional] 
**VerticalSpace** | Pointer to **int32** | The vertical spacing of adjacent vertical ports.1 represents has space,0 or null represents no space. | [optional] 

## Methods

### NewOswPortLayoutCoordinateVO

`func NewOswPortLayoutCoordinateVO() *OswPortLayoutCoordinateVO`

NewOswPortLayoutCoordinateVO instantiates a new OswPortLayoutCoordinateVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswPortLayoutCoordinateVOWithDefaults

`func NewOswPortLayoutCoordinateVOWithDefaults() *OswPortLayoutCoordinateVO`

NewOswPortLayoutCoordinateVOWithDefaults instantiates a new OswPortLayoutCoordinateVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHorizontalSpace

`func (o *OswPortLayoutCoordinateVO) GetHorizontalSpace() int32`

GetHorizontalSpace returns the HorizontalSpace field if non-nil, zero value otherwise.

### GetHorizontalSpaceOk

`func (o *OswPortLayoutCoordinateVO) GetHorizontalSpaceOk() (*int32, bool)`

GetHorizontalSpaceOk returns a tuple with the HorizontalSpace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHorizontalSpace

`func (o *OswPortLayoutCoordinateVO) SetHorizontalSpace(v int32)`

SetHorizontalSpace sets HorizontalSpace field to given value.

### HasHorizontalSpace

`func (o *OswPortLayoutCoordinateVO) HasHorizontalSpace() bool`

HasHorizontalSpace returns a boolean if a field has been set.

### GetIsCombo

`func (o *OswPortLayoutCoordinateVO) GetIsCombo() bool`

GetIsCombo returns the IsCombo field if non-nil, zero value otherwise.

### GetIsComboOk

`func (o *OswPortLayoutCoordinateVO) GetIsComboOk() (*bool, bool)`

GetIsComboOk returns a tuple with the IsCombo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCombo

`func (o *OswPortLayoutCoordinateVO) SetIsCombo(v bool)`

SetIsCombo sets IsCombo field to given value.

### HasIsCombo

`func (o *OswPortLayoutCoordinateVO) HasIsCombo() bool`

HasIsCombo returns a boolean if a field has been set.

### GetPort

`func (o *OswPortLayoutCoordinateVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OswPortLayoutCoordinateVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OswPortLayoutCoordinateVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OswPortLayoutCoordinateVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortType

`func (o *OswPortLayoutCoordinateVO) GetPortType() int32`

GetPortType returns the PortType field if non-nil, zero value otherwise.

### GetPortTypeOk

`func (o *OswPortLayoutCoordinateVO) GetPortTypeOk() (*int32, bool)`

GetPortTypeOk returns a tuple with the PortType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortType

`func (o *OswPortLayoutCoordinateVO) SetPortType(v int32)`

SetPortType sets PortType field to given value.

### HasPortType

`func (o *OswPortLayoutCoordinateVO) HasPortType() bool`

HasPortType returns a boolean if a field has been set.

### GetVerticalSpace

`func (o *OswPortLayoutCoordinateVO) GetVerticalSpace() int32`

GetVerticalSpace returns the VerticalSpace field if non-nil, zero value otherwise.

### GetVerticalSpaceOk

`func (o *OswPortLayoutCoordinateVO) GetVerticalSpaceOk() (*int32, bool)`

GetVerticalSpaceOk returns a tuple with the VerticalSpace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerticalSpace

`func (o *OswPortLayoutCoordinateVO) SetVerticalSpace(v int32)`

SetVerticalSpace sets VerticalSpace field to given value.

### HasVerticalSpace

`func (o *OswPortLayoutCoordinateVO) HasVerticalSpace() bool`

HasVerticalSpace returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


