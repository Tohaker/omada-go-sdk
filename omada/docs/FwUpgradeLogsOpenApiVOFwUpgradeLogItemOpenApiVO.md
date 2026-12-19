# FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]FwUpgradeLogItemOpenApiVO**](FwUpgradeLogItemOpenApiVO.md) | Items on the current page. | [optional] 
**Statistics** | Pointer to [**FwUpgradeStatisticsOpenApiVO**](FwUpgradeStatisticsOpenApiVO.md) | Statistic for different task trigger type. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO

`func NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO() *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO`

NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO instantiates a new FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVOWithDefaults

`func NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVOWithDefaults() *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO`

NewFwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVOWithDefaults instantiates a new FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetData() []FwUpgradeLogItemOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetDataOk() (*[]FwUpgradeLogItemOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) SetData(v []FwUpgradeLogItemOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetStatistics

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetStatistics() FwUpgradeStatisticsOpenApiVO`

GetStatistics returns the Statistics field if non-nil, zero value otherwise.

### GetStatisticsOk

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetStatisticsOk() (*FwUpgradeStatisticsOpenApiVO, bool)`

GetStatisticsOk returns a tuple with the Statistics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatistics

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) SetStatistics(v FwUpgradeStatisticsOpenApiVO)`

SetStatistics sets Statistics field to given value.

### HasStatistics

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) HasStatistics() bool`

HasStatistics returns a boolean if a field has been set.

### GetTotalRows

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *FwUpgradeLogsOpenApiVOFwUpgradeLogItemOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


