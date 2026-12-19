# BatchOperationClientVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **[]string** | Id of client to be operated or excluded. | [optional] 
**Operation** | **int32** | operation, 0:block；1:restore; 2:remove. | 
**SelectType** | Pointer to **string** | Batch Operation Type. Options: all | include | exclude. | [optional] 

## Methods

### NewBatchOperationClientVO

`func NewBatchOperationClientVO(operation int32, ) *BatchOperationClientVO`

NewBatchOperationClientVO instantiates a new BatchOperationClientVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchOperationClientVOWithDefaults

`func NewBatchOperationClientVOWithDefaults() *BatchOperationClientVO`

NewBatchOperationClientVOWithDefaults instantiates a new BatchOperationClientVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *BatchOperationClientVO) GetId() []string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BatchOperationClientVO) GetIdOk() (*[]string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BatchOperationClientVO) SetId(v []string)`

SetId sets Id field to given value.

### HasId

`func (o *BatchOperationClientVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOperation

`func (o *BatchOperationClientVO) GetOperation() int32`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *BatchOperationClientVO) GetOperationOk() (*int32, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *BatchOperationClientVO) SetOperation(v int32)`

SetOperation sets Operation field to given value.


### GetSelectType

`func (o *BatchOperationClientVO) GetSelectType() string`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *BatchOperationClientVO) GetSelectTypeOk() (*string, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *BatchOperationClientVO) SetSelectType(v string)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *BatchOperationClientVO) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


