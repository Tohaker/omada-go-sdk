# FwUpgradeLogItemOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndTime** | Pointer to **int64** | Task execution end time. | [optional] 
**ExeTime** | Pointer to **int64** | Execution time of the firmware upgrade task as a UNIX timestamp. Unit: millisecond. | [optional] 
**LogId** | Pointer to **string** | Log identity. | [optional] 
**NextExeTime** | Pointer to **int64** | Next execution time of the firmware upgrade task as a UNIX timestamp. Unit: millisecond. | [optional] 
**Operator** | Pointer to **string** | Task execution trigger operator. | [optional] 
**ResultInfo** | Pointer to [**FwUpgradeLogResInfoOpenApiVO**](FwUpgradeLogResInfoOpenApiVO.md) | Update statistic for one update task execution. | [optional] 
**ResultType** | Pointer to **int32** | Update task execution status, should be a value as follows: 0(Success), 1(Partial success), 2(Failed), 3(Pending) | [optional] 
**ScheduleType** | Pointer to **int32** | Update task trigger way, should be a value as follows: 0(Run now), 1(Scheduled), 2(Repeat),  3(Onboarding), 4(Roll back), 5(Retry) | [optional] 
**TaskId** | Pointer to **string** | Corresponding update task id. | [optional] 
**TaskName** | Pointer to **string** | Corresponding update task name. | [optional] 

## Methods

### NewFwUpgradeLogItemOpenApiVO

`func NewFwUpgradeLogItemOpenApiVO() *FwUpgradeLogItemOpenApiVO`

NewFwUpgradeLogItemOpenApiVO instantiates a new FwUpgradeLogItemOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeLogItemOpenApiVOWithDefaults

`func NewFwUpgradeLogItemOpenApiVOWithDefaults() *FwUpgradeLogItemOpenApiVO`

NewFwUpgradeLogItemOpenApiVOWithDefaults instantiates a new FwUpgradeLogItemOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndTime

`func (o *FwUpgradeLogItemOpenApiVO) GetEndTime() int64`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *FwUpgradeLogItemOpenApiVO) GetEndTimeOk() (*int64, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *FwUpgradeLogItemOpenApiVO) SetEndTime(v int64)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *FwUpgradeLogItemOpenApiVO) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetExeTime

`func (o *FwUpgradeLogItemOpenApiVO) GetExeTime() int64`

GetExeTime returns the ExeTime field if non-nil, zero value otherwise.

### GetExeTimeOk

`func (o *FwUpgradeLogItemOpenApiVO) GetExeTimeOk() (*int64, bool)`

GetExeTimeOk returns a tuple with the ExeTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExeTime

`func (o *FwUpgradeLogItemOpenApiVO) SetExeTime(v int64)`

SetExeTime sets ExeTime field to given value.

### HasExeTime

`func (o *FwUpgradeLogItemOpenApiVO) HasExeTime() bool`

HasExeTime returns a boolean if a field has been set.

### GetLogId

`func (o *FwUpgradeLogItemOpenApiVO) GetLogId() string`

GetLogId returns the LogId field if non-nil, zero value otherwise.

### GetLogIdOk

`func (o *FwUpgradeLogItemOpenApiVO) GetLogIdOk() (*string, bool)`

GetLogIdOk returns a tuple with the LogId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogId

`func (o *FwUpgradeLogItemOpenApiVO) SetLogId(v string)`

SetLogId sets LogId field to given value.

### HasLogId

`func (o *FwUpgradeLogItemOpenApiVO) HasLogId() bool`

HasLogId returns a boolean if a field has been set.

### GetNextExeTime

`func (o *FwUpgradeLogItemOpenApiVO) GetNextExeTime() int64`

GetNextExeTime returns the NextExeTime field if non-nil, zero value otherwise.

### GetNextExeTimeOk

`func (o *FwUpgradeLogItemOpenApiVO) GetNextExeTimeOk() (*int64, bool)`

GetNextExeTimeOk returns a tuple with the NextExeTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextExeTime

`func (o *FwUpgradeLogItemOpenApiVO) SetNextExeTime(v int64)`

SetNextExeTime sets NextExeTime field to given value.

### HasNextExeTime

`func (o *FwUpgradeLogItemOpenApiVO) HasNextExeTime() bool`

HasNextExeTime returns a boolean if a field has been set.

### GetOperator

`func (o *FwUpgradeLogItemOpenApiVO) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *FwUpgradeLogItemOpenApiVO) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *FwUpgradeLogItemOpenApiVO) SetOperator(v string)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *FwUpgradeLogItemOpenApiVO) HasOperator() bool`

HasOperator returns a boolean if a field has been set.

### GetResultInfo

`func (o *FwUpgradeLogItemOpenApiVO) GetResultInfo() FwUpgradeLogResInfoOpenApiVO`

GetResultInfo returns the ResultInfo field if non-nil, zero value otherwise.

### GetResultInfoOk

`func (o *FwUpgradeLogItemOpenApiVO) GetResultInfoOk() (*FwUpgradeLogResInfoOpenApiVO, bool)`

GetResultInfoOk returns a tuple with the ResultInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResultInfo

`func (o *FwUpgradeLogItemOpenApiVO) SetResultInfo(v FwUpgradeLogResInfoOpenApiVO)`

SetResultInfo sets ResultInfo field to given value.

### HasResultInfo

`func (o *FwUpgradeLogItemOpenApiVO) HasResultInfo() bool`

HasResultInfo returns a boolean if a field has been set.

### GetResultType

`func (o *FwUpgradeLogItemOpenApiVO) GetResultType() int32`

GetResultType returns the ResultType field if non-nil, zero value otherwise.

### GetResultTypeOk

`func (o *FwUpgradeLogItemOpenApiVO) GetResultTypeOk() (*int32, bool)`

GetResultTypeOk returns a tuple with the ResultType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResultType

`func (o *FwUpgradeLogItemOpenApiVO) SetResultType(v int32)`

SetResultType sets ResultType field to given value.

### HasResultType

`func (o *FwUpgradeLogItemOpenApiVO) HasResultType() bool`

HasResultType returns a boolean if a field has been set.

### GetScheduleType

`func (o *FwUpgradeLogItemOpenApiVO) GetScheduleType() int32`

GetScheduleType returns the ScheduleType field if non-nil, zero value otherwise.

### GetScheduleTypeOk

`func (o *FwUpgradeLogItemOpenApiVO) GetScheduleTypeOk() (*int32, bool)`

GetScheduleTypeOk returns a tuple with the ScheduleType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleType

`func (o *FwUpgradeLogItemOpenApiVO) SetScheduleType(v int32)`

SetScheduleType sets ScheduleType field to given value.

### HasScheduleType

`func (o *FwUpgradeLogItemOpenApiVO) HasScheduleType() bool`

HasScheduleType returns a boolean if a field has been set.

### GetTaskId

`func (o *FwUpgradeLogItemOpenApiVO) GetTaskId() string`

GetTaskId returns the TaskId field if non-nil, zero value otherwise.

### GetTaskIdOk

`func (o *FwUpgradeLogItemOpenApiVO) GetTaskIdOk() (*string, bool)`

GetTaskIdOk returns a tuple with the TaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskId

`func (o *FwUpgradeLogItemOpenApiVO) SetTaskId(v string)`

SetTaskId sets TaskId field to given value.

### HasTaskId

`func (o *FwUpgradeLogItemOpenApiVO) HasTaskId() bool`

HasTaskId returns a boolean if a field has been set.

### GetTaskName

`func (o *FwUpgradeLogItemOpenApiVO) GetTaskName() string`

GetTaskName returns the TaskName field if non-nil, zero value otherwise.

### GetTaskNameOk

`func (o *FwUpgradeLogItemOpenApiVO) GetTaskNameOk() (*string, bool)`

GetTaskNameOk returns a tuple with the TaskName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskName

`func (o *FwUpgradeLogItemOpenApiVO) SetTaskName(v string)`

SetTaskName sets TaskName field to given value.

### HasTaskName

`func (o *FwUpgradeLogItemOpenApiVO) HasTaskName() bool`

HasTaskName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


