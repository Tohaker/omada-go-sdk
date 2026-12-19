# DashboardDistributionVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EapDistribution** | Pointer to [**EapDistributionVO**](EapDistributionVO.md) | EAP client distribution statistics. | [optional] 
**SwitchDistribution** | Pointer to [**SwitchDistributionVO**](SwitchDistributionVO.md) | Switch client distribution statistics. | [optional] 

## Methods

### NewDashboardDistributionVO

`func NewDashboardDistributionVO() *DashboardDistributionVO`

NewDashboardDistributionVO instantiates a new DashboardDistributionVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardDistributionVOWithDefaults

`func NewDashboardDistributionVOWithDefaults() *DashboardDistributionVO`

NewDashboardDistributionVOWithDefaults instantiates a new DashboardDistributionVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEapDistribution

`func (o *DashboardDistributionVO) GetEapDistribution() EapDistributionVO`

GetEapDistribution returns the EapDistribution field if non-nil, zero value otherwise.

### GetEapDistributionOk

`func (o *DashboardDistributionVO) GetEapDistributionOk() (*EapDistributionVO, bool)`

GetEapDistributionOk returns a tuple with the EapDistribution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEapDistribution

`func (o *DashboardDistributionVO) SetEapDistribution(v EapDistributionVO)`

SetEapDistribution sets EapDistribution field to given value.

### HasEapDistribution

`func (o *DashboardDistributionVO) HasEapDistribution() bool`

HasEapDistribution returns a boolean if a field has been set.

### GetSwitchDistribution

`func (o *DashboardDistributionVO) GetSwitchDistribution() SwitchDistributionVO`

GetSwitchDistribution returns the SwitchDistribution field if non-nil, zero value otherwise.

### GetSwitchDistributionOk

`func (o *DashboardDistributionVO) GetSwitchDistributionOk() (*SwitchDistributionVO, bool)`

GetSwitchDistributionOk returns a tuple with the SwitchDistribution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwitchDistribution

`func (o *DashboardDistributionVO) SetSwitchDistribution(v SwitchDistributionVO)`

SetSwitchDistribution sets SwitchDistribution field to given value.

### HasSwitchDistribution

`func (o *DashboardDistributionVO) HasSwitchDistribution() bool`

HasSwitchDistribution returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


