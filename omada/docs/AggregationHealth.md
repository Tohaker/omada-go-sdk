# AggregationHealth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Calculating** | Pointer to **int32** | Number of items whose health is being calculated. | [optional] 
**Disconnected** | Pointer to **int32** | Number of disconnected items. | [optional] 
**Fair** | Pointer to **int32** | Number of items with fair health. | [optional] 
**Good** | Pointer to **int32** | Number of items with good health. | [optional] 
**NoData** | Pointer to **int32** | Number of items without health data. | [optional] 
**Poor** | Pointer to **int32** | Number of items with poor health. | [optional] 
**Total** | Pointer to **int32** | Total number of items. | [optional] 

## Methods

### NewAggregationHealth

`func NewAggregationHealth() *AggregationHealth`

NewAggregationHealth instantiates a new AggregationHealth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAggregationHealthWithDefaults

`func NewAggregationHealthWithDefaults() *AggregationHealth`

NewAggregationHealthWithDefaults instantiates a new AggregationHealth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculating

`func (o *AggregationHealth) GetCalculating() int32`

GetCalculating returns the Calculating field if non-nil, zero value otherwise.

### GetCalculatingOk

`func (o *AggregationHealth) GetCalculatingOk() (*int32, bool)`

GetCalculatingOk returns a tuple with the Calculating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculating

`func (o *AggregationHealth) SetCalculating(v int32)`

SetCalculating sets Calculating field to given value.

### HasCalculating

`func (o *AggregationHealth) HasCalculating() bool`

HasCalculating returns a boolean if a field has been set.

### GetDisconnected

`func (o *AggregationHealth) GetDisconnected() int32`

GetDisconnected returns the Disconnected field if non-nil, zero value otherwise.

### GetDisconnectedOk

`func (o *AggregationHealth) GetDisconnectedOk() (*int32, bool)`

GetDisconnectedOk returns a tuple with the Disconnected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisconnected

`func (o *AggregationHealth) SetDisconnected(v int32)`

SetDisconnected sets Disconnected field to given value.

### HasDisconnected

`func (o *AggregationHealth) HasDisconnected() bool`

HasDisconnected returns a boolean if a field has been set.

### GetFair

`func (o *AggregationHealth) GetFair() int32`

GetFair returns the Fair field if non-nil, zero value otherwise.

### GetFairOk

`func (o *AggregationHealth) GetFairOk() (*int32, bool)`

GetFairOk returns a tuple with the Fair field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFair

`func (o *AggregationHealth) SetFair(v int32)`

SetFair sets Fair field to given value.

### HasFair

`func (o *AggregationHealth) HasFair() bool`

HasFair returns a boolean if a field has been set.

### GetGood

`func (o *AggregationHealth) GetGood() int32`

GetGood returns the Good field if non-nil, zero value otherwise.

### GetGoodOk

`func (o *AggregationHealth) GetGoodOk() (*int32, bool)`

GetGoodOk returns a tuple with the Good field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGood

`func (o *AggregationHealth) SetGood(v int32)`

SetGood sets Good field to given value.

### HasGood

`func (o *AggregationHealth) HasGood() bool`

HasGood returns a boolean if a field has been set.

### GetNoData

`func (o *AggregationHealth) GetNoData() int32`

GetNoData returns the NoData field if non-nil, zero value otherwise.

### GetNoDataOk

`func (o *AggregationHealth) GetNoDataOk() (*int32, bool)`

GetNoDataOk returns a tuple with the NoData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoData

`func (o *AggregationHealth) SetNoData(v int32)`

SetNoData sets NoData field to given value.

### HasNoData

`func (o *AggregationHealth) HasNoData() bool`

HasNoData returns a boolean if a field has been set.

### GetPoor

`func (o *AggregationHealth) GetPoor() int32`

GetPoor returns the Poor field if non-nil, zero value otherwise.

### GetPoorOk

`func (o *AggregationHealth) GetPoorOk() (*int32, bool)`

GetPoorOk returns a tuple with the Poor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoor

`func (o *AggregationHealth) SetPoor(v int32)`

SetPoor sets Poor field to given value.

### HasPoor

`func (o *AggregationHealth) HasPoor() bool`

HasPoor returns a boolean if a field has been set.

### GetTotal

`func (o *AggregationHealth) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *AggregationHealth) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *AggregationHealth) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *AggregationHealth) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


