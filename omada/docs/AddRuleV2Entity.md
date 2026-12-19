# AddRuleV2Entity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Applications** | Pointer to **[]int32** | Application ID list can be obtained from &#39;Get application list&#39; interface. Required when selectType is &#39;include&#39;; it can be empty when selectType is &#39;all&#39; or &#39;exclude&#39;. | [optional] 
**Qos** | **bool** | Enable qos. true:enable / false:disable | 
**QosClass** | Pointer to **int32** | The QoS class should be a value as follows: 0: Others; 1: Class 1; 2: Class 2; 3: Class 3. Required when QoS is enabled. | [optional] 
**RuleName** | **string** | Rule name. It should be 1 - 512 characters | 
**Schedule** | **string** | Schedule profile ID, which can be queried by request： Get time range profile list. | 
**SelectType** | **string** | Application selection mode should be a value as follows: include: include selected applications; exclude: exclude selected applications; all: include all applications. | 

## Methods

### NewAddRuleV2Entity

`func NewAddRuleV2Entity(qos bool, ruleName string, schedule string, selectType string, ) *AddRuleV2Entity`

NewAddRuleV2Entity instantiates a new AddRuleV2Entity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddRuleV2EntityWithDefaults

`func NewAddRuleV2EntityWithDefaults() *AddRuleV2Entity`

NewAddRuleV2EntityWithDefaults instantiates a new AddRuleV2Entity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplications

`func (o *AddRuleV2Entity) GetApplications() []int32`

GetApplications returns the Applications field if non-nil, zero value otherwise.

### GetApplicationsOk

`func (o *AddRuleV2Entity) GetApplicationsOk() (*[]int32, bool)`

GetApplicationsOk returns a tuple with the Applications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplications

`func (o *AddRuleV2Entity) SetApplications(v []int32)`

SetApplications sets Applications field to given value.

### HasApplications

`func (o *AddRuleV2Entity) HasApplications() bool`

HasApplications returns a boolean if a field has been set.

### GetQos

`func (o *AddRuleV2Entity) GetQos() bool`

GetQos returns the Qos field if non-nil, zero value otherwise.

### GetQosOk

`func (o *AddRuleV2Entity) GetQosOk() (*bool, bool)`

GetQosOk returns a tuple with the Qos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQos

`func (o *AddRuleV2Entity) SetQos(v bool)`

SetQos sets Qos field to given value.


### GetQosClass

`func (o *AddRuleV2Entity) GetQosClass() int32`

GetQosClass returns the QosClass field if non-nil, zero value otherwise.

### GetQosClassOk

`func (o *AddRuleV2Entity) GetQosClassOk() (*int32, bool)`

GetQosClassOk returns a tuple with the QosClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQosClass

`func (o *AddRuleV2Entity) SetQosClass(v int32)`

SetQosClass sets QosClass field to given value.

### HasQosClass

`func (o *AddRuleV2Entity) HasQosClass() bool`

HasQosClass returns a boolean if a field has been set.

### GetRuleName

`func (o *AddRuleV2Entity) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *AddRuleV2Entity) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *AddRuleV2Entity) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.


### GetSchedule

`func (o *AddRuleV2Entity) GetSchedule() string`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *AddRuleV2Entity) GetScheduleOk() (*string, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *AddRuleV2Entity) SetSchedule(v string)`

SetSchedule sets Schedule field to given value.


### GetSelectType

`func (o *AddRuleV2Entity) GetSelectType() string`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *AddRuleV2Entity) GetSelectTypeOk() (*string, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *AddRuleV2Entity) SetSelectType(v string)`

SetSelectType sets SelectType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


