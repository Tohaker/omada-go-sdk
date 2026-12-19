# FwUpgradeStatisticsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**All** | Pointer to **int32** | All triggered task count. | [optional] 
**Automatic** | Pointer to **int32** | Task count triggered by &#39;Repeat, Onboarding, Roll back, Retry&#39;. | [optional] 
**Now** | Pointer to **int32** | Task count triggered by &#39;do now&#39;. | [optional] 
**Scheduled** | Pointer to **int32** | Task count triggered by &#39;schedule&#39;. | [optional] 

## Methods

### NewFwUpgradeStatisticsOpenApiVO

`func NewFwUpgradeStatisticsOpenApiVO() *FwUpgradeStatisticsOpenApiVO`

NewFwUpgradeStatisticsOpenApiVO instantiates a new FwUpgradeStatisticsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeStatisticsOpenApiVOWithDefaults

`func NewFwUpgradeStatisticsOpenApiVOWithDefaults() *FwUpgradeStatisticsOpenApiVO`

NewFwUpgradeStatisticsOpenApiVOWithDefaults instantiates a new FwUpgradeStatisticsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAll

`func (o *FwUpgradeStatisticsOpenApiVO) GetAll() int32`

GetAll returns the All field if non-nil, zero value otherwise.

### GetAllOk

`func (o *FwUpgradeStatisticsOpenApiVO) GetAllOk() (*int32, bool)`

GetAllOk returns a tuple with the All field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAll

`func (o *FwUpgradeStatisticsOpenApiVO) SetAll(v int32)`

SetAll sets All field to given value.

### HasAll

`func (o *FwUpgradeStatisticsOpenApiVO) HasAll() bool`

HasAll returns a boolean if a field has been set.

### GetAutomatic

`func (o *FwUpgradeStatisticsOpenApiVO) GetAutomatic() int32`

GetAutomatic returns the Automatic field if non-nil, zero value otherwise.

### GetAutomaticOk

`func (o *FwUpgradeStatisticsOpenApiVO) GetAutomaticOk() (*int32, bool)`

GetAutomaticOk returns a tuple with the Automatic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutomatic

`func (o *FwUpgradeStatisticsOpenApiVO) SetAutomatic(v int32)`

SetAutomatic sets Automatic field to given value.

### HasAutomatic

`func (o *FwUpgradeStatisticsOpenApiVO) HasAutomatic() bool`

HasAutomatic returns a boolean if a field has been set.

### GetNow

`func (o *FwUpgradeStatisticsOpenApiVO) GetNow() int32`

GetNow returns the Now field if non-nil, zero value otherwise.

### GetNowOk

`func (o *FwUpgradeStatisticsOpenApiVO) GetNowOk() (*int32, bool)`

GetNowOk returns a tuple with the Now field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNow

`func (o *FwUpgradeStatisticsOpenApiVO) SetNow(v int32)`

SetNow sets Now field to given value.

### HasNow

`func (o *FwUpgradeStatisticsOpenApiVO) HasNow() bool`

HasNow returns a boolean if a field has been set.

### GetScheduled

`func (o *FwUpgradeStatisticsOpenApiVO) GetScheduled() int32`

GetScheduled returns the Scheduled field if non-nil, zero value otherwise.

### GetScheduledOk

`func (o *FwUpgradeStatisticsOpenApiVO) GetScheduledOk() (*int32, bool)`

GetScheduledOk returns a tuple with the Scheduled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduled

`func (o *FwUpgradeStatisticsOpenApiVO) SetScheduled(v int32)`

SetScheduled sets Scheduled field to given value.

### HasScheduled

`func (o *FwUpgradeStatisticsOpenApiVO) HasScheduled() bool`

HasScheduled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


