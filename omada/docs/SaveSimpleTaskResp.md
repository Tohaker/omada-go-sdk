# SaveSimpleTaskResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NextExecuteTime** | Pointer to **int64** | Next execution time (epoch millis) | [optional] 

## Methods

### NewSaveSimpleTaskResp

`func NewSaveSimpleTaskResp() *SaveSimpleTaskResp`

NewSaveSimpleTaskResp instantiates a new SaveSimpleTaskResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSaveSimpleTaskRespWithDefaults

`func NewSaveSimpleTaskRespWithDefaults() *SaveSimpleTaskResp`

NewSaveSimpleTaskRespWithDefaults instantiates a new SaveSimpleTaskResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNextExecuteTime

`func (o *SaveSimpleTaskResp) GetNextExecuteTime() int64`

GetNextExecuteTime returns the NextExecuteTime field if non-nil, zero value otherwise.

### GetNextExecuteTimeOk

`func (o *SaveSimpleTaskResp) GetNextExecuteTimeOk() (*int64, bool)`

GetNextExecuteTimeOk returns a tuple with the NextExecuteTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextExecuteTime

`func (o *SaveSimpleTaskResp) SetNextExecuteTime(v int64)`

SetNextExecuteTime sets NextExecuteTime field to given value.

### HasNextExecuteTime

`func (o *SaveSimpleTaskResp) HasNextExecuteTime() bool`

HasNextExecuteTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


