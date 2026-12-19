# GridVOPlanUpgradeModelList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]PlanUpgradeModelList**](PlanUpgradeModelList.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewGridVOPlanUpgradeModelList

`func NewGridVOPlanUpgradeModelList() *GridVOPlanUpgradeModelList`

NewGridVOPlanUpgradeModelList instantiates a new GridVOPlanUpgradeModelList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGridVOPlanUpgradeModelListWithDefaults

`func NewGridVOPlanUpgradeModelListWithDefaults() *GridVOPlanUpgradeModelList`

NewGridVOPlanUpgradeModelListWithDefaults instantiates a new GridVOPlanUpgradeModelList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *GridVOPlanUpgradeModelList) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *GridVOPlanUpgradeModelList) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *GridVOPlanUpgradeModelList) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *GridVOPlanUpgradeModelList) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *GridVOPlanUpgradeModelList) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *GridVOPlanUpgradeModelList) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *GridVOPlanUpgradeModelList) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *GridVOPlanUpgradeModelList) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *GridVOPlanUpgradeModelList) GetData() []PlanUpgradeModelList`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GridVOPlanUpgradeModelList) GetDataOk() (*[]PlanUpgradeModelList, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GridVOPlanUpgradeModelList) SetData(v []PlanUpgradeModelList)`

SetData sets Data field to given value.

### HasData

`func (o *GridVOPlanUpgradeModelList) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *GridVOPlanUpgradeModelList) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *GridVOPlanUpgradeModelList) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *GridVOPlanUpgradeModelList) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *GridVOPlanUpgradeModelList) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


