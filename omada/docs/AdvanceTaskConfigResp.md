# AdvanceTaskConfigResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | Pointer to **int32** | Channel: 0: stable; 1: RC; 2: beta | [optional] 
**Id** | Pointer to **string** | Advanced task ID, unified primary ID and equivalent to taskId | [optional] 
**Onboarding** | Pointer to **bool** | Trigger for newly onboarded / reconnected devices in real time | [optional] 
**ScheduleTime** | Pointer to [**ScheduleTime**](ScheduleTime.md) | Schedule time information | [optional] 
**SelectModelAndFws** | Pointer to [**[]SelectModelAndFws**](SelectModelAndFws.md) | Select models and firmwares | [optional] 
**SelectSites** | Pointer to [**SelectSitesResponse**](SelectSitesResponse.md) | Select sites | [optional] 
**TaskId** | Pointer to **string** | Task id | [optional] 
**TaskName** | Pointer to **string** | Task name | [optional] 
**UpgradeType** | Pointer to **int32** | Upgrade type: 0: cloud; 1: local | [optional] 

## Methods

### NewAdvanceTaskConfigResp

`func NewAdvanceTaskConfigResp() *AdvanceTaskConfigResp`

NewAdvanceTaskConfigResp instantiates a new AdvanceTaskConfigResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdvanceTaskConfigRespWithDefaults

`func NewAdvanceTaskConfigRespWithDefaults() *AdvanceTaskConfigResp`

NewAdvanceTaskConfigRespWithDefaults instantiates a new AdvanceTaskConfigResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *AdvanceTaskConfigResp) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *AdvanceTaskConfigResp) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *AdvanceTaskConfigResp) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *AdvanceTaskConfigResp) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetId

`func (o *AdvanceTaskConfigResp) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AdvanceTaskConfigResp) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AdvanceTaskConfigResp) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AdvanceTaskConfigResp) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOnboarding

`func (o *AdvanceTaskConfigResp) GetOnboarding() bool`

GetOnboarding returns the Onboarding field if non-nil, zero value otherwise.

### GetOnboardingOk

`func (o *AdvanceTaskConfigResp) GetOnboardingOk() (*bool, bool)`

GetOnboardingOk returns a tuple with the Onboarding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnboarding

`func (o *AdvanceTaskConfigResp) SetOnboarding(v bool)`

SetOnboarding sets Onboarding field to given value.

### HasOnboarding

`func (o *AdvanceTaskConfigResp) HasOnboarding() bool`

HasOnboarding returns a boolean if a field has been set.

### GetScheduleTime

`func (o *AdvanceTaskConfigResp) GetScheduleTime() ScheduleTime`

GetScheduleTime returns the ScheduleTime field if non-nil, zero value otherwise.

### GetScheduleTimeOk

`func (o *AdvanceTaskConfigResp) GetScheduleTimeOk() (*ScheduleTime, bool)`

GetScheduleTimeOk returns a tuple with the ScheduleTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleTime

`func (o *AdvanceTaskConfigResp) SetScheduleTime(v ScheduleTime)`

SetScheduleTime sets ScheduleTime field to given value.

### HasScheduleTime

`func (o *AdvanceTaskConfigResp) HasScheduleTime() bool`

HasScheduleTime returns a boolean if a field has been set.

### GetSelectModelAndFws

`func (o *AdvanceTaskConfigResp) GetSelectModelAndFws() []SelectModelAndFws`

GetSelectModelAndFws returns the SelectModelAndFws field if non-nil, zero value otherwise.

### GetSelectModelAndFwsOk

`func (o *AdvanceTaskConfigResp) GetSelectModelAndFwsOk() (*[]SelectModelAndFws, bool)`

GetSelectModelAndFwsOk returns a tuple with the SelectModelAndFws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectModelAndFws

`func (o *AdvanceTaskConfigResp) SetSelectModelAndFws(v []SelectModelAndFws)`

SetSelectModelAndFws sets SelectModelAndFws field to given value.

### HasSelectModelAndFws

`func (o *AdvanceTaskConfigResp) HasSelectModelAndFws() bool`

HasSelectModelAndFws returns a boolean if a field has been set.

### GetSelectSites

`func (o *AdvanceTaskConfigResp) GetSelectSites() SelectSitesResponse`

GetSelectSites returns the SelectSites field if non-nil, zero value otherwise.

### GetSelectSitesOk

`func (o *AdvanceTaskConfigResp) GetSelectSitesOk() (*SelectSitesResponse, bool)`

GetSelectSitesOk returns a tuple with the SelectSites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectSites

`func (o *AdvanceTaskConfigResp) SetSelectSites(v SelectSitesResponse)`

SetSelectSites sets SelectSites field to given value.

### HasSelectSites

`func (o *AdvanceTaskConfigResp) HasSelectSites() bool`

HasSelectSites returns a boolean if a field has been set.

### GetTaskId

`func (o *AdvanceTaskConfigResp) GetTaskId() string`

GetTaskId returns the TaskId field if non-nil, zero value otherwise.

### GetTaskIdOk

`func (o *AdvanceTaskConfigResp) GetTaskIdOk() (*string, bool)`

GetTaskIdOk returns a tuple with the TaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskId

`func (o *AdvanceTaskConfigResp) SetTaskId(v string)`

SetTaskId sets TaskId field to given value.

### HasTaskId

`func (o *AdvanceTaskConfigResp) HasTaskId() bool`

HasTaskId returns a boolean if a field has been set.

### GetTaskName

`func (o *AdvanceTaskConfigResp) GetTaskName() string`

GetTaskName returns the TaskName field if non-nil, zero value otherwise.

### GetTaskNameOk

`func (o *AdvanceTaskConfigResp) GetTaskNameOk() (*string, bool)`

GetTaskNameOk returns a tuple with the TaskName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskName

`func (o *AdvanceTaskConfigResp) SetTaskName(v string)`

SetTaskName sets TaskName field to given value.

### HasTaskName

`func (o *AdvanceTaskConfigResp) HasTaskName() bool`

HasTaskName returns a boolean if a field has been set.

### GetUpgradeType

`func (o *AdvanceTaskConfigResp) GetUpgradeType() int32`

GetUpgradeType returns the UpgradeType field if non-nil, zero value otherwise.

### GetUpgradeTypeOk

`func (o *AdvanceTaskConfigResp) GetUpgradeTypeOk() (*int32, bool)`

GetUpgradeTypeOk returns a tuple with the UpgradeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeType

`func (o *AdvanceTaskConfigResp) SetUpgradeType(v int32)`

SetUpgradeType sets UpgradeType field to given value.

### HasUpgradeType

`func (o *AdvanceTaskConfigResp) HasUpgradeType() bool`

HasUpgradeType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


