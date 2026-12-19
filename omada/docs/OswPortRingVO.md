# OswPortRingVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ControlVlan** | Pointer to **int32** | Control VLAN ID | [optional] 
**RingId** | Pointer to **int32** | ERPS Ring ID, unique within the site, ranging from 1 to 255 | [optional] 

## Methods

### NewOswPortRingVO

`func NewOswPortRingVO() *OswPortRingVO`

NewOswPortRingVO instantiates a new OswPortRingVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswPortRingVOWithDefaults

`func NewOswPortRingVOWithDefaults() *OswPortRingVO`

NewOswPortRingVOWithDefaults instantiates a new OswPortRingVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControlVlan

`func (o *OswPortRingVO) GetControlVlan() int32`

GetControlVlan returns the ControlVlan field if non-nil, zero value otherwise.

### GetControlVlanOk

`func (o *OswPortRingVO) GetControlVlanOk() (*int32, bool)`

GetControlVlanOk returns a tuple with the ControlVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlVlan

`func (o *OswPortRingVO) SetControlVlan(v int32)`

SetControlVlan sets ControlVlan field to given value.

### HasControlVlan

`func (o *OswPortRingVO) HasControlVlan() bool`

HasControlVlan returns a boolean if a field has been set.

### GetRingId

`func (o *OswPortRingVO) GetRingId() int32`

GetRingId returns the RingId field if non-nil, zero value otherwise.

### GetRingIdOk

`func (o *OswPortRingVO) GetRingIdOk() (*int32, bool)`

GetRingIdOk returns a tuple with the RingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRingId

`func (o *OswPortRingVO) SetRingId(v int32)`

SetRingId sets RingId field to given value.

### HasRingId

`func (o *OswPortRingVO) HasRingId() bool`

HasRingId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


