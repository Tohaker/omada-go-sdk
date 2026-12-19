# SwitchPortName

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name should contain 1 to 128 characters, without leading or trailing spaces. It cannot contain ? or \&quot;, cannot start with +, @, &#x3D; or -, and cannot contain emoji characters. | 

## Methods

### NewSwitchPortName

`func NewSwitchPortName(name string, ) *SwitchPortName`

NewSwitchPortName instantiates a new SwitchPortName object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSwitchPortNameWithDefaults

`func NewSwitchPortNameWithDefaults() *SwitchPortName`

NewSwitchPortNameWithDefaults instantiates a new SwitchPortName object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SwitchPortName) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SwitchPortName) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SwitchPortName) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


