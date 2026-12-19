# OsgPortGeneralConfigVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Port** | Pointer to **int32** | Port Id. | [optional] 
**Resource** | Pointer to **int32** | Port configuration source. | [optional] 
**TagSet** | Pointer to **[]string** | Port labels. | [optional] 

## Methods

### NewOsgPortGeneralConfigVO

`func NewOsgPortGeneralConfigVO() *OsgPortGeneralConfigVO`

NewOsgPortGeneralConfigVO instantiates a new OsgPortGeneralConfigVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgPortGeneralConfigVOWithDefaults

`func NewOsgPortGeneralConfigVOWithDefaults() *OsgPortGeneralConfigVO`

NewOsgPortGeneralConfigVOWithDefaults instantiates a new OsgPortGeneralConfigVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPort

`func (o *OsgPortGeneralConfigVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OsgPortGeneralConfigVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OsgPortGeneralConfigVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OsgPortGeneralConfigVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetResource

`func (o *OsgPortGeneralConfigVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *OsgPortGeneralConfigVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *OsgPortGeneralConfigVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *OsgPortGeneralConfigVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetTagSet

`func (o *OsgPortGeneralConfigVO) GetTagSet() []string`

GetTagSet returns the TagSet field if non-nil, zero value otherwise.

### GetTagSetOk

`func (o *OsgPortGeneralConfigVO) GetTagSetOk() (*[]string, bool)`

GetTagSetOk returns a tuple with the TagSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagSet

`func (o *OsgPortGeneralConfigVO) SetTagSet(v []string)`

SetTagSet sets TagSet field to given value.

### HasTagSet

`func (o *OsgPortGeneralConfigVO) HasTagSet() bool`

HasTagSet returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


