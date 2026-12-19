# FwLogDetailWithStatAndDataOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datalist** | Pointer to [**[]FwUpgradeLogDetailDataOpenApiVO**](FwUpgradeLogDetailDataOpenApiVO.md) | Update detail of the devices for one update task execution. | [optional] 
**Models** | Pointer to **[]string** | Related models in the update task. | [optional] 
**Stat** | Pointer to [**FwUpgradeLogDetailStatOpenApiVO**](FwUpgradeLogDetailStatOpenApiVO.md) | Update statistic for one update task execution. | [optional] 

## Methods

### NewFwLogDetailWithStatAndDataOpenApiVO

`func NewFwLogDetailWithStatAndDataOpenApiVO() *FwLogDetailWithStatAndDataOpenApiVO`

NewFwLogDetailWithStatAndDataOpenApiVO instantiates a new FwLogDetailWithStatAndDataOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwLogDetailWithStatAndDataOpenApiVOWithDefaults

`func NewFwLogDetailWithStatAndDataOpenApiVOWithDefaults() *FwLogDetailWithStatAndDataOpenApiVO`

NewFwLogDetailWithStatAndDataOpenApiVOWithDefaults instantiates a new FwLogDetailWithStatAndDataOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatalist

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetDatalist() []FwUpgradeLogDetailDataOpenApiVO`

GetDatalist returns the Datalist field if non-nil, zero value otherwise.

### GetDatalistOk

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetDatalistOk() (*[]FwUpgradeLogDetailDataOpenApiVO, bool)`

GetDatalistOk returns a tuple with the Datalist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatalist

`func (o *FwLogDetailWithStatAndDataOpenApiVO) SetDatalist(v []FwUpgradeLogDetailDataOpenApiVO)`

SetDatalist sets Datalist field to given value.

### HasDatalist

`func (o *FwLogDetailWithStatAndDataOpenApiVO) HasDatalist() bool`

HasDatalist returns a boolean if a field has been set.

### GetModels

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetModels() []string`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetModelsOk() (*[]string, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *FwLogDetailWithStatAndDataOpenApiVO) SetModels(v []string)`

SetModels sets Models field to given value.

### HasModels

`func (o *FwLogDetailWithStatAndDataOpenApiVO) HasModels() bool`

HasModels returns a boolean if a field has been set.

### GetStat

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetStat() FwUpgradeLogDetailStatOpenApiVO`

GetStat returns the Stat field if non-nil, zero value otherwise.

### GetStatOk

`func (o *FwLogDetailWithStatAndDataOpenApiVO) GetStatOk() (*FwUpgradeLogDetailStatOpenApiVO, bool)`

GetStatOk returns a tuple with the Stat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStat

`func (o *FwLogDetailWithStatAndDataOpenApiVO) SetStat(v FwUpgradeLogDetailStatOpenApiVO)`

SetStat sets Stat field to given value.

### HasStat

`func (o *FwLogDetailWithStatAndDataOpenApiVO) HasStat() bool`

HasStat returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


