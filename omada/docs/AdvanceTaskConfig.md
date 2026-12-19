# AdvanceTaskConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | Pointer to **int32** | Channel: 0: stable; 1: RC; 2: beta | [optional] 
**Onboarding** | Pointer to **bool** | Trigger for newly onboarded / reconnected devices in real time | [optional] 
**RunNow** | Pointer to **bool** | Run now: true: run now; false: not run now | [optional] 
**ScheduleTime** | Pointer to [**ScheduleTime**](ScheduleTime.md) | Schedule time information | [optional] 
**SelectModelAndFws** | Pointer to [**[]SelectModelAndFws**](SelectModelAndFws.md) | Select models and firmwares | [optional] 
**SelectSites** | Pointer to [**SelectSites**](SelectSites.md) | Select sites | [optional] 
**TaskId** | Pointer to **string** | Task id | [optional] 
**TaskName** | Pointer to **string** | Task name | [optional] 
**UpgradeType** | **int32** | Upgrade type: 0: cloud; 1: local | 

## Methods

### NewAdvanceTaskConfig

`func NewAdvanceTaskConfig(upgradeType int32, ) *AdvanceTaskConfig`

NewAdvanceTaskConfig instantiates a new AdvanceTaskConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdvanceTaskConfigWithDefaults

`func NewAdvanceTaskConfigWithDefaults() *AdvanceTaskConfig`

NewAdvanceTaskConfigWithDefaults instantiates a new AdvanceTaskConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *AdvanceTaskConfig) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *AdvanceTaskConfig) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *AdvanceTaskConfig) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *AdvanceTaskConfig) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetOnboarding

`func (o *AdvanceTaskConfig) GetOnboarding() bool`

GetOnboarding returns the Onboarding field if non-nil, zero value otherwise.

### GetOnboardingOk

`func (o *AdvanceTaskConfig) GetOnboardingOk() (*bool, bool)`

GetOnboardingOk returns a tuple with the Onboarding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnboarding

`func (o *AdvanceTaskConfig) SetOnboarding(v bool)`

SetOnboarding sets Onboarding field to given value.

### HasOnboarding

`func (o *AdvanceTaskConfig) HasOnboarding() bool`

HasOnboarding returns a boolean if a field has been set.

### GetRunNow

`func (o *AdvanceTaskConfig) GetRunNow() bool`

GetRunNow returns the RunNow field if non-nil, zero value otherwise.

### GetRunNowOk

`func (o *AdvanceTaskConfig) GetRunNowOk() (*bool, bool)`

GetRunNowOk returns a tuple with the RunNow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunNow

`func (o *AdvanceTaskConfig) SetRunNow(v bool)`

SetRunNow sets RunNow field to given value.

### HasRunNow

`func (o *AdvanceTaskConfig) HasRunNow() bool`

HasRunNow returns a boolean if a field has been set.

### GetScheduleTime

`func (o *AdvanceTaskConfig) GetScheduleTime() ScheduleTime`

GetScheduleTime returns the ScheduleTime field if non-nil, zero value otherwise.

### GetScheduleTimeOk

`func (o *AdvanceTaskConfig) GetScheduleTimeOk() (*ScheduleTime, bool)`

GetScheduleTimeOk returns a tuple with the ScheduleTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleTime

`func (o *AdvanceTaskConfig) SetScheduleTime(v ScheduleTime)`

SetScheduleTime sets ScheduleTime field to given value.

### HasScheduleTime

`func (o *AdvanceTaskConfig) HasScheduleTime() bool`

HasScheduleTime returns a boolean if a field has been set.

### GetSelectModelAndFws

`func (o *AdvanceTaskConfig) GetSelectModelAndFws() []SelectModelAndFws`

GetSelectModelAndFws returns the SelectModelAndFws field if non-nil, zero value otherwise.

### GetSelectModelAndFwsOk

`func (o *AdvanceTaskConfig) GetSelectModelAndFwsOk() (*[]SelectModelAndFws, bool)`

GetSelectModelAndFwsOk returns a tuple with the SelectModelAndFws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectModelAndFws

`func (o *AdvanceTaskConfig) SetSelectModelAndFws(v []SelectModelAndFws)`

SetSelectModelAndFws sets SelectModelAndFws field to given value.

### HasSelectModelAndFws

`func (o *AdvanceTaskConfig) HasSelectModelAndFws() bool`

HasSelectModelAndFws returns a boolean if a field has been set.

### GetSelectSites

`func (o *AdvanceTaskConfig) GetSelectSites() SelectSites`

GetSelectSites returns the SelectSites field if non-nil, zero value otherwise.

### GetSelectSitesOk

`func (o *AdvanceTaskConfig) GetSelectSitesOk() (*SelectSites, bool)`

GetSelectSitesOk returns a tuple with the SelectSites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectSites

`func (o *AdvanceTaskConfig) SetSelectSites(v SelectSites)`

SetSelectSites sets SelectSites field to given value.

### HasSelectSites

`func (o *AdvanceTaskConfig) HasSelectSites() bool`

HasSelectSites returns a boolean if a field has been set.

### GetTaskId

`func (o *AdvanceTaskConfig) GetTaskId() string`

GetTaskId returns the TaskId field if non-nil, zero value otherwise.

### GetTaskIdOk

`func (o *AdvanceTaskConfig) GetTaskIdOk() (*string, bool)`

GetTaskIdOk returns a tuple with the TaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskId

`func (o *AdvanceTaskConfig) SetTaskId(v string)`

SetTaskId sets TaskId field to given value.

### HasTaskId

`func (o *AdvanceTaskConfig) HasTaskId() bool`

HasTaskId returns a boolean if a field has been set.

### GetTaskName

`func (o *AdvanceTaskConfig) GetTaskName() string`

GetTaskName returns the TaskName field if non-nil, zero value otherwise.

### GetTaskNameOk

`func (o *AdvanceTaskConfig) GetTaskNameOk() (*string, bool)`

GetTaskNameOk returns a tuple with the TaskName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskName

`func (o *AdvanceTaskConfig) SetTaskName(v string)`

SetTaskName sets TaskName field to given value.

### HasTaskName

`func (o *AdvanceTaskConfig) HasTaskName() bool`

HasTaskName returns a boolean if a field has been set.

### GetUpgradeType

`func (o *AdvanceTaskConfig) GetUpgradeType() int32`

GetUpgradeType returns the UpgradeType field if non-nil, zero value otherwise.

### GetUpgradeTypeOk

`func (o *AdvanceTaskConfig) GetUpgradeTypeOk() (*int32, bool)`

GetUpgradeTypeOk returns a tuple with the UpgradeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeType

`func (o *AdvanceTaskConfig) SetUpgradeType(v int32)`

SetUpgradeType sets UpgradeType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


