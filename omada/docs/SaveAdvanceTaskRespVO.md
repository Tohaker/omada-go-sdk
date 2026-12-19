# SaveAdvanceTaskRespVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConflictSiteModels** | Pointer to [**[]ConflictSiteModelVO**](ConflictSiteModelVO.md) | Same model selected for the same site to update should only be included in one task. If some model you are trying to configure in this task has already been configured in another task for the same site, conflict site and model will be returned in this field with error. | [optional] 
**Id** | Pointer to **string** | Task ID, unified primary ID | [optional] 
**TaskId** | Pointer to **string** | Task ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | [optional] 
**TaskName** | Pointer to **string** | Successfully saved task name. | [optional] 

## Methods

### NewSaveAdvanceTaskRespVO

`func NewSaveAdvanceTaskRespVO() *SaveAdvanceTaskRespVO`

NewSaveAdvanceTaskRespVO instantiates a new SaveAdvanceTaskRespVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSaveAdvanceTaskRespVOWithDefaults

`func NewSaveAdvanceTaskRespVOWithDefaults() *SaveAdvanceTaskRespVO`

NewSaveAdvanceTaskRespVOWithDefaults instantiates a new SaveAdvanceTaskRespVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConflictSiteModels

`func (o *SaveAdvanceTaskRespVO) GetConflictSiteModels() []ConflictSiteModelVO`

GetConflictSiteModels returns the ConflictSiteModels field if non-nil, zero value otherwise.

### GetConflictSiteModelsOk

`func (o *SaveAdvanceTaskRespVO) GetConflictSiteModelsOk() (*[]ConflictSiteModelVO, bool)`

GetConflictSiteModelsOk returns a tuple with the ConflictSiteModels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConflictSiteModels

`func (o *SaveAdvanceTaskRespVO) SetConflictSiteModels(v []ConflictSiteModelVO)`

SetConflictSiteModels sets ConflictSiteModels field to given value.

### HasConflictSiteModels

`func (o *SaveAdvanceTaskRespVO) HasConflictSiteModels() bool`

HasConflictSiteModels returns a boolean if a field has been set.

### GetId

`func (o *SaveAdvanceTaskRespVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SaveAdvanceTaskRespVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SaveAdvanceTaskRespVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SaveAdvanceTaskRespVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTaskId

`func (o *SaveAdvanceTaskRespVO) GetTaskId() string`

GetTaskId returns the TaskId field if non-nil, zero value otherwise.

### GetTaskIdOk

`func (o *SaveAdvanceTaskRespVO) GetTaskIdOk() (*string, bool)`

GetTaskIdOk returns a tuple with the TaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskId

`func (o *SaveAdvanceTaskRespVO) SetTaskId(v string)`

SetTaskId sets TaskId field to given value.

### HasTaskId

`func (o *SaveAdvanceTaskRespVO) HasTaskId() bool`

HasTaskId returns a boolean if a field has been set.

### GetTaskName

`func (o *SaveAdvanceTaskRespVO) GetTaskName() string`

GetTaskName returns the TaskName field if non-nil, zero value otherwise.

### GetTaskNameOk

`func (o *SaveAdvanceTaskRespVO) GetTaskNameOk() (*string, bool)`

GetTaskNameOk returns a tuple with the TaskName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskName

`func (o *SaveAdvanceTaskRespVO) SetTaskName(v string)`

SetTaskName sets TaskName field to given value.

### HasTaskName

`func (o *SaveAdvanceTaskRespVO) HasTaskName() bool`

HasTaskName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


