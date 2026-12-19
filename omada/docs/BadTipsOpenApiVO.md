# BadTipsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompoundModel** | Pointer to **string** | Device Model with ModelVersion, specified model will contains its 16-bits code. | [optional] 
**Count** | Pointer to **int32** | Device count of the organization that use the firmware corresponding to this bad status version. | [optional] 
**Id** | Pointer to **string** | Device Model Identity. | [optional] 
**Model** | Pointer to **string** | Device Model. | [optional] 
**ShowModel** | Pointer to **string** | Device Model with ModelVersion, format: {model} vx.y | [optional] 
**Status** | Pointer to **int32** | Firmware bad status type, should be a value as follows: 0(normal), 1(critical), 2(revoked). | [optional] 

## Methods

### NewBadTipsOpenApiVO

`func NewBadTipsOpenApiVO() *BadTipsOpenApiVO`

NewBadTipsOpenApiVO instantiates a new BadTipsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBadTipsOpenApiVOWithDefaults

`func NewBadTipsOpenApiVOWithDefaults() *BadTipsOpenApiVO`

NewBadTipsOpenApiVOWithDefaults instantiates a new BadTipsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompoundModel

`func (o *BadTipsOpenApiVO) GetCompoundModel() string`

GetCompoundModel returns the CompoundModel field if non-nil, zero value otherwise.

### GetCompoundModelOk

`func (o *BadTipsOpenApiVO) GetCompoundModelOk() (*string, bool)`

GetCompoundModelOk returns a tuple with the CompoundModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompoundModel

`func (o *BadTipsOpenApiVO) SetCompoundModel(v string)`

SetCompoundModel sets CompoundModel field to given value.

### HasCompoundModel

`func (o *BadTipsOpenApiVO) HasCompoundModel() bool`

HasCompoundModel returns a boolean if a field has been set.

### GetCount

`func (o *BadTipsOpenApiVO) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *BadTipsOpenApiVO) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *BadTipsOpenApiVO) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *BadTipsOpenApiVO) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetId

`func (o *BadTipsOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BadTipsOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BadTipsOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *BadTipsOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetModel

`func (o *BadTipsOpenApiVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *BadTipsOpenApiVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *BadTipsOpenApiVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *BadTipsOpenApiVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetShowModel

`func (o *BadTipsOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *BadTipsOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *BadTipsOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *BadTipsOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStatus

`func (o *BadTipsOpenApiVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BadTipsOpenApiVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BadTipsOpenApiVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *BadTipsOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


