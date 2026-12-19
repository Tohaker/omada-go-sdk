# AnomalyGridV2VOAnomalyAggregateVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Statistic** | Pointer to [**InsightAnomalyStatV2VO**](InsightAnomalyStatV2VO.md) |  | [optional] 
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]AnomalyAggregateVO**](AnomalyAggregateVO.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewAnomalyGridV2VOAnomalyAggregateVO

`func NewAnomalyGridV2VOAnomalyAggregateVO() *AnomalyGridV2VOAnomalyAggregateVO`

NewAnomalyGridV2VOAnomalyAggregateVO instantiates a new AnomalyGridV2VOAnomalyAggregateVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnomalyGridV2VOAnomalyAggregateVOWithDefaults

`func NewAnomalyGridV2VOAnomalyAggregateVOWithDefaults() *AnomalyGridV2VOAnomalyAggregateVO`

NewAnomalyGridV2VOAnomalyAggregateVOWithDefaults instantiates a new AnomalyGridV2VOAnomalyAggregateVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatistic

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetStatistic() InsightAnomalyStatV2VO`

GetStatistic returns the Statistic field if non-nil, zero value otherwise.

### GetStatisticOk

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetStatisticOk() (*InsightAnomalyStatV2VO, bool)`

GetStatisticOk returns a tuple with the Statistic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatistic

`func (o *AnomalyGridV2VOAnomalyAggregateVO) SetStatistic(v InsightAnomalyStatV2VO)`

SetStatistic sets Statistic field to given value.

### HasStatistic

`func (o *AnomalyGridV2VOAnomalyAggregateVO) HasStatistic() bool`

HasStatistic returns a boolean if a field has been set.

### GetCurrentPage

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *AnomalyGridV2VOAnomalyAggregateVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *AnomalyGridV2VOAnomalyAggregateVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *AnomalyGridV2VOAnomalyAggregateVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *AnomalyGridV2VOAnomalyAggregateVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetData() []AnomalyAggregateVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetDataOk() (*[]AnomalyAggregateVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AnomalyGridV2VOAnomalyAggregateVO) SetData(v []AnomalyAggregateVO)`

SetData sets Data field to given value.

### HasData

`func (o *AnomalyGridV2VOAnomalyAggregateVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *AnomalyGridV2VOAnomalyAggregateVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *AnomalyGridV2VOAnomalyAggregateVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *AnomalyGridV2VOAnomalyAggregateVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


