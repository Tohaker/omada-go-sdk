# CreatePortTagResVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier of the created port label; the same value as tagId. | [optional] 
**Name** | **string** | Port label name should contain 1 to 128 ASCII characters. | 
**Resource** | Pointer to **int32** | Data Source. Resource should be a value as follows: 0: new created; 1: from template; 2: override | [optional] 
**TagId** | **string** | Port label ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | 

## Methods

### NewCreatePortTagResVO

`func NewCreatePortTagResVO(name string, tagId string, ) *CreatePortTagResVO`

NewCreatePortTagResVO instantiates a new CreatePortTagResVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePortTagResVOWithDefaults

`func NewCreatePortTagResVOWithDefaults() *CreatePortTagResVO`

NewCreatePortTagResVOWithDefaults instantiates a new CreatePortTagResVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreatePortTagResVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreatePortTagResVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreatePortTagResVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreatePortTagResVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *CreatePortTagResVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreatePortTagResVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreatePortTagResVO) SetName(v string)`

SetName sets Name field to given value.


### GetResource

`func (o *CreatePortTagResVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *CreatePortTagResVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *CreatePortTagResVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *CreatePortTagResVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetTagId

`func (o *CreatePortTagResVO) GetTagId() string`

GetTagId returns the TagId field if non-nil, zero value otherwise.

### GetTagIdOk

`func (o *CreatePortTagResVO) GetTagIdOk() (*string, bool)`

GetTagIdOk returns a tuple with the TagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagId

`func (o *CreatePortTagResVO) SetTagId(v string)`

SetTagId sets TagId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


