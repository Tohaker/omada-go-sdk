# AllTimeVoucherSummaryOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to [**VoucherSummaryOpenApiVO**](VoucherSummaryOpenApiVO.md) | Summary of all created vouchers, including deleted vouchers | [optional] 
**Current** | Pointer to [**VoucherSummaryOpenApiVO**](VoucherSummaryOpenApiVO.md) | Summary of current vouchers | [optional] 
**Expired** | Pointer to [**VoucherSummaryOpenApiVO**](VoucherSummaryOpenApiVO.md) | Summary of expired vouchers | [optional] 
**InUse** | Pointer to [**VoucherSummaryOpenApiVO**](VoucherSummaryOpenApiVO.md) | Summary of in use vouchers | [optional] 
**SupportVoucherTrafficStat** | Pointer to **bool** | Whether the controller support voucher traffic statistics | [optional] 
**Unused** | Pointer to [**VoucherSummaryOpenApiVO**](VoucherSummaryOpenApiVO.md) | Summary of unused vouchers | [optional] 

## Methods

### NewAllTimeVoucherSummaryOpenApiVO

`func NewAllTimeVoucherSummaryOpenApiVO() *AllTimeVoucherSummaryOpenApiVO`

NewAllTimeVoucherSummaryOpenApiVO instantiates a new AllTimeVoucherSummaryOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAllTimeVoucherSummaryOpenApiVOWithDefaults

`func NewAllTimeVoucherSummaryOpenApiVOWithDefaults() *AllTimeVoucherSummaryOpenApiVO`

NewAllTimeVoucherSummaryOpenApiVOWithDefaults instantiates a new AllTimeVoucherSummaryOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *AllTimeVoucherSummaryOpenApiVO) GetCreated() VoucherSummaryOpenApiVO`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetCreatedOk() (*VoucherSummaryOpenApiVO, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AllTimeVoucherSummaryOpenApiVO) SetCreated(v VoucherSummaryOpenApiVO)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AllTimeVoucherSummaryOpenApiVO) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetCurrent

`func (o *AllTimeVoucherSummaryOpenApiVO) GetCurrent() VoucherSummaryOpenApiVO`

GetCurrent returns the Current field if non-nil, zero value otherwise.

### GetCurrentOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetCurrentOk() (*VoucherSummaryOpenApiVO, bool)`

GetCurrentOk returns a tuple with the Current field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrent

`func (o *AllTimeVoucherSummaryOpenApiVO) SetCurrent(v VoucherSummaryOpenApiVO)`

SetCurrent sets Current field to given value.

### HasCurrent

`func (o *AllTimeVoucherSummaryOpenApiVO) HasCurrent() bool`

HasCurrent returns a boolean if a field has been set.

### GetExpired

`func (o *AllTimeVoucherSummaryOpenApiVO) GetExpired() VoucherSummaryOpenApiVO`

GetExpired returns the Expired field if non-nil, zero value otherwise.

### GetExpiredOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetExpiredOk() (*VoucherSummaryOpenApiVO, bool)`

GetExpiredOk returns a tuple with the Expired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpired

`func (o *AllTimeVoucherSummaryOpenApiVO) SetExpired(v VoucherSummaryOpenApiVO)`

SetExpired sets Expired field to given value.

### HasExpired

`func (o *AllTimeVoucherSummaryOpenApiVO) HasExpired() bool`

HasExpired returns a boolean if a field has been set.

### GetInUse

`func (o *AllTimeVoucherSummaryOpenApiVO) GetInUse() VoucherSummaryOpenApiVO`

GetInUse returns the InUse field if non-nil, zero value otherwise.

### GetInUseOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetInUseOk() (*VoucherSummaryOpenApiVO, bool)`

GetInUseOk returns a tuple with the InUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInUse

`func (o *AllTimeVoucherSummaryOpenApiVO) SetInUse(v VoucherSummaryOpenApiVO)`

SetInUse sets InUse field to given value.

### HasInUse

`func (o *AllTimeVoucherSummaryOpenApiVO) HasInUse() bool`

HasInUse returns a boolean if a field has been set.

### GetSupportVoucherTrafficStat

`func (o *AllTimeVoucherSummaryOpenApiVO) GetSupportVoucherTrafficStat() bool`

GetSupportVoucherTrafficStat returns the SupportVoucherTrafficStat field if non-nil, zero value otherwise.

### GetSupportVoucherTrafficStatOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetSupportVoucherTrafficStatOk() (*bool, bool)`

GetSupportVoucherTrafficStatOk returns a tuple with the SupportVoucherTrafficStat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVoucherTrafficStat

`func (o *AllTimeVoucherSummaryOpenApiVO) SetSupportVoucherTrafficStat(v bool)`

SetSupportVoucherTrafficStat sets SupportVoucherTrafficStat field to given value.

### HasSupportVoucherTrafficStat

`func (o *AllTimeVoucherSummaryOpenApiVO) HasSupportVoucherTrafficStat() bool`

HasSupportVoucherTrafficStat returns a boolean if a field has been set.

### GetUnused

`func (o *AllTimeVoucherSummaryOpenApiVO) GetUnused() VoucherSummaryOpenApiVO`

GetUnused returns the Unused field if non-nil, zero value otherwise.

### GetUnusedOk

`func (o *AllTimeVoucherSummaryOpenApiVO) GetUnusedOk() (*VoucherSummaryOpenApiVO, bool)`

GetUnusedOk returns a tuple with the Unused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnused

`func (o *AllTimeVoucherSummaryOpenApiVO) SetUnused(v VoucherSummaryOpenApiVO)`

SetUnused sets Unused field to given value.

### HasUnused

`func (o *AllTimeVoucherSummaryOpenApiVO) HasUnused() bool`

HasUnused returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


