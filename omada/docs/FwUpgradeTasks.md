# FwUpgradeTasks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Models** | Pointer to [**[]ModelTypeInfoOpenApiVO**](ModelTypeInfoOpenApiVO.md) | Selected models | [optional] 
**Operator** | Pointer to **string** | Operator name | [optional] 
**ScheduleType** | Pointer to **int32** | 0: scheduled (single); 1: repeat. Advance only | [optional] 
**SelectType** | Pointer to **int32** | Select site type: 0: all; 1: selected sites | [optional] 
**Sites** | Pointer to [**[]SiteInfoOpenApiVO**](SiteInfoOpenApiVO.md) | Sites Id + Names | [optional] 
**Status** | Pointer to **int32** | Task status: 0: enabled; 1: disabled | [optional] 
**TaskId** | Pointer to **string** | Task id | [optional] 
**TaskName** | Pointer to **string** | Task name | [optional] 
**UpgradeTime** | Pointer to [**UpgradeTime**](UpgradeTime.md) | Upgrade times | [optional] 

## Methods

### NewFwUpgradeTasks

`func NewFwUpgradeTasks() *FwUpgradeTasks`

NewFwUpgradeTasks instantiates a new FwUpgradeTasks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeTasksWithDefaults

`func NewFwUpgradeTasksWithDefaults() *FwUpgradeTasks`

NewFwUpgradeTasksWithDefaults instantiates a new FwUpgradeTasks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModels

`func (o *FwUpgradeTasks) GetModels() []ModelTypeInfoOpenApiVO`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *FwUpgradeTasks) GetModelsOk() (*[]ModelTypeInfoOpenApiVO, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *FwUpgradeTasks) SetModels(v []ModelTypeInfoOpenApiVO)`

SetModels sets Models field to given value.

### HasModels

`func (o *FwUpgradeTasks) HasModels() bool`

HasModels returns a boolean if a field has been set.

### GetOperator

`func (o *FwUpgradeTasks) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *FwUpgradeTasks) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *FwUpgradeTasks) SetOperator(v string)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *FwUpgradeTasks) HasOperator() bool`

HasOperator returns a boolean if a field has been set.

### GetScheduleType

`func (o *FwUpgradeTasks) GetScheduleType() int32`

GetScheduleType returns the ScheduleType field if non-nil, zero value otherwise.

### GetScheduleTypeOk

`func (o *FwUpgradeTasks) GetScheduleTypeOk() (*int32, bool)`

GetScheduleTypeOk returns a tuple with the ScheduleType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleType

`func (o *FwUpgradeTasks) SetScheduleType(v int32)`

SetScheduleType sets ScheduleType field to given value.

### HasScheduleType

`func (o *FwUpgradeTasks) HasScheduleType() bool`

HasScheduleType returns a boolean if a field has been set.

### GetSelectType

`func (o *FwUpgradeTasks) GetSelectType() int32`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *FwUpgradeTasks) GetSelectTypeOk() (*int32, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *FwUpgradeTasks) SetSelectType(v int32)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *FwUpgradeTasks) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.

### GetSites

`func (o *FwUpgradeTasks) GetSites() []SiteInfoOpenApiVO`

GetSites returns the Sites field if non-nil, zero value otherwise.

### GetSitesOk

`func (o *FwUpgradeTasks) GetSitesOk() (*[]SiteInfoOpenApiVO, bool)`

GetSitesOk returns a tuple with the Sites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSites

`func (o *FwUpgradeTasks) SetSites(v []SiteInfoOpenApiVO)`

SetSites sets Sites field to given value.

### HasSites

`func (o *FwUpgradeTasks) HasSites() bool`

HasSites returns a boolean if a field has been set.

### GetStatus

`func (o *FwUpgradeTasks) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *FwUpgradeTasks) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *FwUpgradeTasks) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *FwUpgradeTasks) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTaskId

`func (o *FwUpgradeTasks) GetTaskId() string`

GetTaskId returns the TaskId field if non-nil, zero value otherwise.

### GetTaskIdOk

`func (o *FwUpgradeTasks) GetTaskIdOk() (*string, bool)`

GetTaskIdOk returns a tuple with the TaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskId

`func (o *FwUpgradeTasks) SetTaskId(v string)`

SetTaskId sets TaskId field to given value.

### HasTaskId

`func (o *FwUpgradeTasks) HasTaskId() bool`

HasTaskId returns a boolean if a field has been set.

### GetTaskName

`func (o *FwUpgradeTasks) GetTaskName() string`

GetTaskName returns the TaskName field if non-nil, zero value otherwise.

### GetTaskNameOk

`func (o *FwUpgradeTasks) GetTaskNameOk() (*string, bool)`

GetTaskNameOk returns a tuple with the TaskName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskName

`func (o *FwUpgradeTasks) SetTaskName(v string)`

SetTaskName sets TaskName field to given value.

### HasTaskName

`func (o *FwUpgradeTasks) HasTaskName() bool`

HasTaskName returns a boolean if a field has been set.

### GetUpgradeTime

`func (o *FwUpgradeTasks) GetUpgradeTime() UpgradeTime`

GetUpgradeTime returns the UpgradeTime field if non-nil, zero value otherwise.

### GetUpgradeTimeOk

`func (o *FwUpgradeTasks) GetUpgradeTimeOk() (*UpgradeTime, bool)`

GetUpgradeTimeOk returns a tuple with the UpgradeTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeTime

`func (o *FwUpgradeTasks) SetUpgradeTime(v UpgradeTime)`

SetUpgradeTime sets UpgradeTime field to given value.

### HasUpgradeTime

`func (o *FwUpgradeTasks) HasUpgradeTime() bool`

HasUpgradeTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


