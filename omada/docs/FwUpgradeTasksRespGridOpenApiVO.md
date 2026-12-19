# FwUpgradeTasksRespGridOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]FwUpgradeTasks**](FwUpgradeTasks.md) | Items on the current page. | [optional] 
**Models** | Pointer to **[]string** | Included showModels | [optional] 
**Statistics** | Pointer to [**Statistic**](Statistic.md) | Upgrade task statistics | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewFwUpgradeTasksRespGridOpenApiVO

`func NewFwUpgradeTasksRespGridOpenApiVO() *FwUpgradeTasksRespGridOpenApiVO`

NewFwUpgradeTasksRespGridOpenApiVO instantiates a new FwUpgradeTasksRespGridOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeTasksRespGridOpenApiVOWithDefaults

`func NewFwUpgradeTasksRespGridOpenApiVOWithDefaults() *FwUpgradeTasksRespGridOpenApiVO`

NewFwUpgradeTasksRespGridOpenApiVOWithDefaults instantiates a new FwUpgradeTasksRespGridOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetData() []FwUpgradeTasks`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetDataOk() (*[]FwUpgradeTasks, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetData(v []FwUpgradeTasks)`

SetData sets Data field to given value.

### HasData

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetModels

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetModels() []string`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetModelsOk() (*[]string, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetModels(v []string)`

SetModels sets Models field to given value.

### HasModels

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasModels() bool`

HasModels returns a boolean if a field has been set.

### GetStatistics

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetStatistics() Statistic`

GetStatistics returns the Statistics field if non-nil, zero value otherwise.

### GetStatisticsOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetStatisticsOk() (*Statistic, bool)`

GetStatisticsOk returns a tuple with the Statistics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatistics

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetStatistics(v Statistic)`

SetStatistics sets Statistics field to given value.

### HasStatistics

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasStatistics() bool`

HasStatistics returns a boolean if a field has been set.

### GetTotalRows

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *FwUpgradeTasksRespGridOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *FwUpgradeTasksRespGridOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *FwUpgradeTasksRespGridOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


