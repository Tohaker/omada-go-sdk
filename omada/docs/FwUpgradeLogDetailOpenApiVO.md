# FwUpgradeLogDetailOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**FwLogDetailWithStatAndDataOpenApiVO**](FwLogDetailWithStatAndDataOpenApiVO.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int32** | Total rows of all items. | [optional] 

## Methods

### NewFwUpgradeLogDetailOpenApiVO

`func NewFwUpgradeLogDetailOpenApiVO() *FwUpgradeLogDetailOpenApiVO`

NewFwUpgradeLogDetailOpenApiVO instantiates a new FwUpgradeLogDetailOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeLogDetailOpenApiVOWithDefaults

`func NewFwUpgradeLogDetailOpenApiVOWithDefaults() *FwUpgradeLogDetailOpenApiVO`

NewFwUpgradeLogDetailOpenApiVOWithDefaults instantiates a new FwUpgradeLogDetailOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *FwUpgradeLogDetailOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *FwUpgradeLogDetailOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *FwUpgradeLogDetailOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *FwUpgradeLogDetailOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *FwUpgradeLogDetailOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *FwUpgradeLogDetailOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *FwUpgradeLogDetailOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *FwUpgradeLogDetailOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *FwUpgradeLogDetailOpenApiVO) GetData() FwLogDetailWithStatAndDataOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *FwUpgradeLogDetailOpenApiVO) GetDataOk() (*FwLogDetailWithStatAndDataOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *FwUpgradeLogDetailOpenApiVO) SetData(v FwLogDetailWithStatAndDataOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *FwUpgradeLogDetailOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *FwUpgradeLogDetailOpenApiVO) GetTotalRows() int32`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *FwUpgradeLogDetailOpenApiVO) GetTotalRowsOk() (*int32, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *FwUpgradeLogDetailOpenApiVO) SetTotalRows(v int32)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *FwUpgradeLogDetailOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


