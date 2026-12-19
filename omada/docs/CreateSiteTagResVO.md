# CreateSiteTagResVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier of the created site tag; the same value as tagId. | [optional] 
**Name** | **string** | Tag name should contain 1 to 128 ASCII characters. | 
**TagId** | **string** | Tag ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | 

## Methods

### NewCreateSiteTagResVO

`func NewCreateSiteTagResVO(name string, tagId string, ) *CreateSiteTagResVO`

NewCreateSiteTagResVO instantiates a new CreateSiteTagResVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateSiteTagResVOWithDefaults

`func NewCreateSiteTagResVOWithDefaults() *CreateSiteTagResVO`

NewCreateSiteTagResVOWithDefaults instantiates a new CreateSiteTagResVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreateSiteTagResVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreateSiteTagResVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreateSiteTagResVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreateSiteTagResVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *CreateSiteTagResVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateSiteTagResVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateSiteTagResVO) SetName(v string)`

SetName sets Name field to given value.


### GetTagId

`func (o *CreateSiteTagResVO) GetTagId() string`

GetTagId returns the TagId field if non-nil, zero value otherwise.

### GetTagIdOk

`func (o *CreateSiteTagResVO) GetTagIdOk() (*string, bool)`

GetTagIdOk returns a tuple with the TagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagId

`func (o *CreateSiteTagResVO) SetTagId(v string)`

SetTagId sets TagId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


