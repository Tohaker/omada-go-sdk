# SimpleTaskConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExcludeModels** | Pointer to [**[]ModelTypeInfoOpenApiVO**](ModelTypeInfoOpenApiVO.md) | Models to exclude from the upgrade task | [optional] 
**Times** | Pointer to [**[]FwUpgradeTimeWindow**](FwUpgradeTimeWindow.md) | Time windows for the upgrade task | [optional] 

## Methods

### NewSimpleTaskConfig

`func NewSimpleTaskConfig() *SimpleTaskConfig`

NewSimpleTaskConfig instantiates a new SimpleTaskConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSimpleTaskConfigWithDefaults

`func NewSimpleTaskConfigWithDefaults() *SimpleTaskConfig`

NewSimpleTaskConfigWithDefaults instantiates a new SimpleTaskConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExcludeModels

`func (o *SimpleTaskConfig) GetExcludeModels() []ModelTypeInfoOpenApiVO`

GetExcludeModels returns the ExcludeModels field if non-nil, zero value otherwise.

### GetExcludeModelsOk

`func (o *SimpleTaskConfig) GetExcludeModelsOk() (*[]ModelTypeInfoOpenApiVO, bool)`

GetExcludeModelsOk returns a tuple with the ExcludeModels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludeModels

`func (o *SimpleTaskConfig) SetExcludeModels(v []ModelTypeInfoOpenApiVO)`

SetExcludeModels sets ExcludeModels field to given value.

### HasExcludeModels

`func (o *SimpleTaskConfig) HasExcludeModels() bool`

HasExcludeModels returns a boolean if a field has been set.

### GetTimes

`func (o *SimpleTaskConfig) GetTimes() []FwUpgradeTimeWindow`

GetTimes returns the Times field if non-nil, zero value otherwise.

### GetTimesOk

`func (o *SimpleTaskConfig) GetTimesOk() (*[]FwUpgradeTimeWindow, bool)`

GetTimesOk returns a tuple with the Times field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimes

`func (o *SimpleTaskConfig) SetTimes(v []FwUpgradeTimeWindow)`

SetTimes sets Times field to given value.

### HasTimes

`func (o *SimpleTaskConfig) HasTimes() bool`

HasTimes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


